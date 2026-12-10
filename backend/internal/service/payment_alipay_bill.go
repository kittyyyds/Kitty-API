package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"entgo.io/ent/dialect"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	alipayBillOrderWindowLead       = 30 * time.Second
	alipayBillOrderWindowGrace      = 2 * time.Minute
	alipayBillMaxLookback           = 24 * time.Hour
	alipayBillManualVerifyCooldown  = 2 * time.Second
	alipayBillMaxAmountCollisionTry = 100
)

var (
	alipayBillCSTZone = time.FixedZone("CST", 8*3600)

	alipayBillVerifyThrottleMu sync.Mutex
	alipayBillLastVerifyAt     = make(map[string]time.Time)
)

type alipayBillLogFetcher interface {
	ProviderKey() string
	MatchMode() string
	MerchantIdentityMetadata() map[string]string
	QueryAccountLogs(ctx context.Context, startTime, endTime time.Time) ([]provider.AlipayBillLogItem, error)
}

func shouldAlipayBillIncrementAmount(cfg map[string]string) bool {
	if cfg == nil {
		return true
	}
	matchMode := strings.ToLower(strings.TrimSpace(cfg["matchMode"]))
	disableRaw := strings.ToLower(strings.TrimSpace(cfg["disableAmountIncrement"]))
	disableInc := disableRaw == "true" || disableRaw == "1" || disableRaw == "yes"
	return !(disableInc && matchMode == provider.AlipayBillMatchModeOrderOnly)
}

// allocateAlipayBillPayAmountInTx 为同实例下并发 PENDING 的 alipay_bill 订单分配唯一的实付金额（±0.01 元），避免撞单。
func (s *PaymentService) allocateAlipayBillPayAmountInTx(
	ctx context.Context,
	tx *dbent.Tx,
	sel *payment.InstanceSelection,
	baseAmount float64,
) (float64, error) {
	if sel == nil || !shouldAlipayBillIncrementAmount(sel.Config) {
		return baseAmount, nil
	}

	instID := strings.TrimSpace(sel.InstanceID)
	if tx.Client().Driver() != nil && tx.Client().Driver().Dialect() == dialect.Postgres {
		lockScope := instID
		if lockScope == "" {
			lockScope = "default"
		}
		if _, err := tx.Client().ExecContext(
			ctx,
			"SELECT pg_advisory_xact_lock(hashtextextended('alipay_bill_alloc:' || $1::text, 0))",
			lockScope,
		); err != nil {
			slog.Warn("alipay_bill advisory lock failed, continuing within tx", "instanceID", instID, "error", err)
		}
	}

	q := tx.PaymentOrder.Query().
		Where(
			paymentorder.StatusEQ(OrderStatusPending),
			paymentorder.ExpiresAtGT(time.Now()),
			paymentorder.Or(
				paymentorder.ProviderKeyEQ(payment.TypeAlipayBill),
				paymentorder.PaymentTypeEQ(payment.TypeAlipayBill),
			),
		)
	if instID != "" {
		q = q.Where(paymentorder.ProviderInstanceIDEQ(instID))
	}
	pendingOrders, err := q.Select(paymentorder.FieldPayAmount).All(ctx)
	if err != nil {
		return 0, fmt.Errorf("query pending alipay_bill orders: %w", err)
	}

	usedCents := make(map[int64]bool, len(pendingOrders))
	for _, po := range pendingOrders {
		usedCents[alipayBillAmountToCents(po.PayAmount)] = true
	}

	baseCents := alipayBillAmountToCents(baseAmount)
	dir := strings.ToLower(strings.TrimSpace(sel.Config["amountAdjustDirection"]))
	for offset := int64(0); offset < alipayBillMaxAmountCollisionTry; offset++ {
		cand := baseCents + offset
		if dir == provider.AlipayBillAdjustDec {
			cand = baseCents - offset
		}
		if cand <= 0 {
			continue
		}
		if !usedCents[cand] {
			return float64(cand) / 100.0, nil
		}
	}

	return 0, infraerrors.TooManyRequests(
		"ALIPAY_BILL_AMOUNT_EXHAUSTED",
		"too many concurrent pending orders with the same amount, please try again shortly",
	)
}

// ReconcileAlipayBillOrders 查询所有待支付状态的 alipay_bill 订单，按实例一次拉取官方账单流水并完成自动匹配入账。
func (s *PaymentService) ReconcileAlipayBillOrders(ctx context.Context) (int, error) {
	if s == nil || s.entClient == nil {
		return 0, nil
	}

	now := time.Now()
	orders, err := s.entClient.PaymentOrder.Query().
		Where(
			paymentorder.StatusEQ(OrderStatusPending),
			paymentorder.ExpiresAtGT(now.Add(-alipayBillOrderWindowGrace)),
			paymentorder.Or(
				paymentorder.ProviderKeyEQ(payment.TypeAlipayBill),
				paymentorder.PaymentTypeEQ(payment.TypeAlipayBill),
			),
		).
		Order(dbent.Asc(paymentorder.FieldCreatedAt), dbent.Asc(paymentorder.FieldID)).
		All(ctx)
	if err != nil {
		return 0, fmt.Errorf("query pending alipay_bill orders: %w", err)
	}
	if len(orders) == 0 {
		return 0, nil
	}

	grouped := make(map[string][]*dbent.PaymentOrder)
	var groupKeys []string
	for _, order := range orders {
		key := strings.TrimSpace(psStringValue(order.ProviderInstanceID))
		if _, exists := grouped[key]; !exists {
			groupKeys = append(groupKeys, key)
		}
		grouped[key] = append(grouped[key], order)
	}

	totalRecovered := 0
	for _, instID := range groupKeys {
		instOrders := grouped[instID]
		fetcher, fErr := s.loadAlipayBillFetcher(ctx, instID, instOrders[0])
		if fErr != nil {
			slog.Warn("[AlipayBillReconcile] load provider failed", "instanceID", instID, "error", fErr)
			continue
		}
		recovered, recErr := s.reconcileAlipayBillOrdersForFetcher(ctx, fetcher, instOrders, now)
		if recErr != nil {
			slog.Warn("[AlipayBillReconcile] query/reconcile failed", "instanceID", instID, "error", recErr)
			continue
		}
		totalRecovered += recovered
	}
	return totalRecovered, nil
}

func (s *PaymentService) reconcileAlipayBillForOrder(ctx context.Context, targetOrder *dbent.PaymentOrder, fetcher alipayBillLogFetcher) (int, error) {
	if s == nil || s.entClient == nil || targetOrder == nil || fetcher == nil {
		return 0, nil
	}

	instID := strings.TrimSpace(psStringValue(targetOrder.ProviderInstanceID))
	throttleKey := instID
	if throttleKey == "" {
		throttleKey = "order:" + strconv.FormatInt(targetOrder.ID, 10)
	}
	if !allowAlipayBillManualVerify(throttleKey, time.Now()) {
		return 0, nil
	}

	now := time.Now()
	orders := []*dbent.PaymentOrder{targetOrder}
	if instID != "" {
		siblings, err := s.entClient.PaymentOrder.Query().
			Where(
				paymentorder.ProviderInstanceIDEQ(instID),
				paymentorder.StatusEQ(OrderStatusPending),
				paymentorder.ExpiresAtGT(now.Add(-alipayBillOrderWindowGrace)),
			).
			Order(dbent.Asc(paymentorder.FieldCreatedAt), dbent.Asc(paymentorder.FieldID)).
			All(ctx)
		if err == nil && len(siblings) > 0 {
			seen := make(map[int64]bool, len(siblings)+1)
			merged := make([]*dbent.PaymentOrder, 0, len(siblings)+1)
			for _, item := range siblings {
				seen[item.ID] = true
				merged = append(merged, item)
			}
			if !seen[targetOrder.ID] {
				merged = append(merged, targetOrder)
			}
			orders = merged
		}
	}
	return s.reconcileAlipayBillOrdersForFetcher(ctx, fetcher, orders, now)
}

func allowAlipayBillManualVerify(key string, now time.Time) bool {
	alipayBillVerifyThrottleMu.Lock()
	defer alipayBillVerifyThrottleMu.Unlock()
	if last, ok := alipayBillLastVerifyAt[key]; ok && now.Sub(last) < alipayBillManualVerifyCooldown {
		return false
	}
	alipayBillLastVerifyAt[key] = now
	return true
}

func (s *PaymentService) loadAlipayBillFetcher(ctx context.Context, instID string, fallbackOrder *dbent.PaymentOrder) (alipayBillLogFetcher, error) {
	if id, err := strconv.ParseInt(instID, 10, 64); err == nil && id > 0 {
		inst, getErr := s.entClient.PaymentProviderInstance.Query().
			Where(paymentproviderinstance.IDEQ(id)).
			Only(ctx)
		if getErr == nil {
			prov, provErr := s.createProviderFromInstance(ctx, inst)
			if provErr != nil {
				return nil, provErr
			}
			ab, ok := prov.(alipayBillLogFetcher)
			if !ok {
				return nil, fmt.Errorf("instance %d is not alipay_bill (%s)", id, inst.ProviderKey)
			}
			return ab, nil
		}
	}
	if fallbackOrder != nil {
		prov, err := s.getOrderProvider(ctx, fallbackOrder)
		if err != nil {
			return nil, err
		}
		if ab, ok := prov.(alipayBillLogFetcher); ok {
			return ab, nil
		}
	}
	return nil, fmt.Errorf("alipay_bill provider instance %q unavailable", instID)
}

type parsedAlipayBillLog struct {
	item    provider.AlipayBillLogItem
	tradeNo string
	amount  float64
	cents   int64
	transAt time.Time
	used    bool
}

type matchedAlipayBillOrder struct {
	order *dbent.PaymentOrder
	log   *parsedAlipayBillLog
}

func (s *PaymentService) reconcileAlipayBillOrdersForFetcher(
	ctx context.Context,
	fetcher alipayBillLogFetcher,
	orders []*dbent.PaymentOrder,
	now time.Time,
) (int, error) {
	if len(orders) == 0 || fetcher == nil {
		return 0, nil
	}

	minCreatedAt := orders[0].CreatedAt
	for _, order := range orders[1:] {
		if order.CreatedAt.Before(minCreatedAt) {
			minCreatedAt = order.CreatedAt
		}
	}
	startTime := minCreatedAt.Add(-alipayBillOrderWindowLead)
	if now.Sub(startTime) > alipayBillMaxLookback {
		startTime = now.Add(-alipayBillMaxLookback)
	}
	endTime := now.Add(alipayBillOrderWindowGrace)

	rawItems, err := fetcher.QueryAccountLogs(ctx, startTime, endTime)
	if err != nil {
		return 0, err
	}
	if len(rawItems) == 0 {
		return 0, nil
	}

	candidates := make([]parsedAlipayBillLog, 0, len(rawItems))
	candidateTradeNos := make([]string, 0, len(rawItems))
	for _, item := range rawItems {
		parsed, ok := parseAlipayBillLogItem(item)
		if !ok {
			continue
		}
		candidates = append(candidates, parsed)
		candidateTradeNos = append(candidateTradeNos, parsed.tradeNo)
	}
	if len(candidates) == 0 {
		return 0, nil
	}

	// 剔除数据库中已被其它订单占用的支付宝流水号，防止一笔收款被重复核销。
	usedRows, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.PaymentTradeNoIn(candidateTradeNos...)).
		Select(paymentorder.FieldPaymentTradeNo).
		All(ctx)
	if err != nil {
		return 0, fmt.Errorf("check used alipay bill trade nos: %w", err)
	}
	usedTradeNos := make(map[string]bool, len(usedRows))
	for _, row := range usedRows {
		if tn := strings.TrimSpace(row.PaymentTradeNo); tn != "" {
			usedTradeNos[tn] = true
		}
	}
	for i := range candidates {
		if usedTradeNos[candidates[i].tradeNo] {
			candidates[i].used = true
		}
	}

	matched := matchAlipayBillOrders(orders, candidates, fetcher.MatchMode())
	recovered := 0
	for _, m := range matched {
		if err := s.HandlePaymentNotification(ctx, &payment.PaymentNotification{
			TradeNo:  m.log.tradeNo,
			OrderID:  m.order.OutTradeNo,
			Amount:   m.log.amount,
			Status:   payment.NotificationStatusSuccess,
			Metadata: fetcher.MerchantIdentityMetadata(),
		}, fetcher.ProviderKey()); err != nil {
			slog.Warn("[AlipayBillReconcile] fulfill matched order failed",
				"orderID", m.order.ID,
				"outTradeNo", m.order.OutTradeNo,
				"tradeNo", m.log.tradeNo,
				"error", err,
			)
			continue
		}
		recovered++
	}
	return recovered, nil
}

func matchAlipayBillOrders(
	orders []*dbent.PaymentOrder,
	candidates []parsedAlipayBillLog,
	matchMode string,
) []matchedAlipayBillOrder {
	matchedByOrderID := make(map[int64]bool, len(orders))
	var results []matchedAlipayBillOrder

	// Pass 1: 优先匹配备注 / 商户单号中携带订单号且金额与时间窗口一致的流水
	for _, order := range orders {
		orderCents := alipayBillAmountToCents(order.PayAmount)
		winStart := order.CreatedAt.Add(-alipayBillOrderWindowLead)
		winEnd := order.ExpiresAt.Add(alipayBillOrderWindowGrace)
		for i := range candidates {
			cand := &candidates[i]
			if cand.used || cand.cents != orderCents {
				continue
			}
			if !cand.transAt.IsZero() && (cand.transAt.Before(winStart) || cand.transAt.After(winEnd)) {
				continue
			}
			if alipayBillLogMatchesOrderNo(cand.item, order.OutTradeNo) {
				cand.used = true
				matchedByOrderID[order.ID] = true
				results = append(results, matchedAlipayBillOrder{order: order, log: cand})
				break
			}
		}
	}

	if strings.EqualFold(strings.TrimSpace(matchMode), provider.AlipayBillMatchModeOrderOnly) {
		return results
	}

	// Pass 2: 订单号未命中时，按唯一金额 + 时间窗口兜底匹配
	for _, order := range orders {
		if matchedByOrderID[order.ID] {
			continue
		}
		orderCents := alipayBillAmountToCents(order.PayAmount)
		winStart := order.CreatedAt.Add(-alipayBillOrderWindowLead)
		winEnd := order.ExpiresAt.Add(alipayBillOrderWindowGrace)
		for i := range candidates {
			cand := &candidates[i]
			if cand.used || cand.cents != orderCents {
				continue
			}
			if !cand.transAt.IsZero() && (cand.transAt.Before(winStart) || cand.transAt.After(winEnd)) {
				continue
			}
			cand.used = true
			matchedByOrderID[order.ID] = true
			results = append(results, matchedAlipayBillOrder{order: order, log: cand})
			break
		}
	}

	return results
}

func parseAlipayBillLogItem(item provider.AlipayBillLogItem) (parsedAlipayBillLog, bool) {
	dir := strings.TrimSpace(item.Direction)
	if dir != "" && dir != "收入" {
		return parsedAlipayBillLog{}, false
	}
	amt, err := strconv.ParseFloat(strings.TrimSpace(item.TransAmount), 64)
	if err != nil || math.IsNaN(amt) || math.IsInf(amt, 0) || amt <= 0 {
		return parsedAlipayBillLog{}, false
	}
	cents := alipayBillAmountToCents(amt)
	if cents <= 0 {
		return parsedAlipayBillLog{}, false
	}

	var transAt time.Time
	if dtStr := strings.TrimSpace(item.TransDt); dtStr != "" {
		if parsedTime, tErr := time.ParseInLocation("2006-01-02 15:04:05", dtStr, alipayBillCSTZone); tErr == nil {
			transAt = parsedTime
		} else if parsedTime, tErr := time.Parse(time.RFC3339, dtStr); tErr == nil {
			transAt = parsedTime
		}
	}

	tradeNo := strings.TrimSpace(item.AccountLogID)
	if tradeNo == "" {
		tradeNo = strings.TrimSpace(item.AliPayOrderNo)
	}
	if tradeNo == "" {
		tradeNo = fmt.Sprintf("ab:%s:%d:%s", transAt.UTC().Format("20060102150405"), cents, strings.TrimSpace(item.TransMemo))
	}

	return parsedAlipayBillLog{
		item:    item,
		tradeNo: tradeNo,
		amount:  float64(cents) / 100.0,
		cents:   cents,
		transAt: transAt,
	}, true
}

func alipayBillLogMatchesOrderNo(item provider.AlipayBillLogItem, outTradeNo string) bool {
	target := strings.ToUpper(strings.TrimSpace(outTradeNo))
	if target == "" {
		return false
	}
	for _, field := range []string{item.MerchantOrderNo, item.TransMemo, item.BizDesc} {
		if strings.Contains(strings.ToUpper(field), target) {
			return true
		}
	}
	return false
}

func alipayBillAmountToCents(v float64) int64 {
	return int64(math.Round(v * 100))
}
