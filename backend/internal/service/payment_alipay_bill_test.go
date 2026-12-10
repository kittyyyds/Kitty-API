//go:build unit

package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type stubAlipayBillLogFetcher struct {
	matchMode string
	appID     string
	items     []provider.AlipayBillLogItem
}

func (f *stubAlipayBillLogFetcher) ProviderKey() string { return payment.TypeAlipayBill }
func (f *stubAlipayBillLogFetcher) MatchMode() string {
	if f.matchMode != "" {
		return f.matchMode
	}
	return provider.AlipayBillMatchModeOrderOrAmount
}
func (f *stubAlipayBillLogFetcher) MerchantIdentityMetadata() map[string]string {
	if f.appID == "" {
		return nil
	}
	return map[string]string{"app_id": f.appID}
}
func (f *stubAlipayBillLogFetcher) QueryAccountLogs(_ context.Context, _, _ time.Time) ([]provider.AlipayBillLogItem, error) {
	return f.items, nil
}

func newAlipayBillServiceTestClient(t *testing.T, name string) *dbent.Client {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+name+"?mode=memory&cache=shared&_fk=1")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestAllocateAlipayBillPayAmountInTx(t *testing.T) {
	ctx := context.Background()
	client := newAlipayBillServiceTestClient(t, "alipay_bill_alloc_test")

	user, err := client.User.Create().
		SetEmail("alloc@example.com").
		SetPasswordHash("hash").
		SetUsername("alloc-user").
		Save(ctx)
	require.NoError(t, err)

	// Insert two existing pending orders occupying 100.00 and 100.01 for instance "7"
	for i, amt := range []float64{100.00, 100.01} {
		_, err = client.PaymentOrder.Create().
			SetUserID(user.ID).
			SetUserEmail(user.Email).
			SetUserName(user.Username).
			SetAmount(100).
			SetPayAmount(amt).
			SetFeeRate(0).
			SetRechargeCode("ALLOC-" + string(rune('A'+i))).
			SetOutTradeNo("sub2_alloc_" + string(rune('a'+i))).
			SetPaymentType(payment.TypeAlipayBill).
			SetPaymentTradeNo("").
			SetProviderInstanceID("7").
			SetProviderKey(payment.TypeAlipayBill).
			SetOrderType(payment.OrderTypeBalance).
			SetStatus(OrderStatusPending).
			SetExpiresAt(time.Now().Add(time.Hour)).
			SetClientIP("127.0.0.1").
			SetSrcHost("kittyapi.xyz").
			Save(ctx)
		require.NoError(t, err)
	}

	svc := &PaymentService{entClient: client}
	selInc := &payment.InstanceSelection{
		InstanceID:  "7",
		ProviderKey: payment.TypeAlipayBill,
		Config:      map[string]string{"matchMode": "order_or_amount"},
	}

	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	gotInc, err := svc.allocateAlipayBillPayAmountInTx(ctx, tx, selInc, 100.00)
	require.NoError(t, err)
	require.InDelta(t, 100.02, gotInc, 0.0001)
	require.NoError(t, tx.Rollback())

	// Decrement direction selects 99.99 when 100.00 is occupied
	selDec := &payment.InstanceSelection{
		InstanceID:  "7",
		ProviderKey: payment.TypeAlipayBill,
		Config:      map[string]string{"matchMode": "order_or_amount", "amountAdjustDirection": "dec"},
	}
	tx2, err := client.Tx(ctx)
	require.NoError(t, err)
	gotDec, err := svc.allocateAlipayBillPayAmountInTx(ctx, tx2, selDec, 100.00)
	require.NoError(t, err)
	require.InDelta(t, 99.99, gotDec, 0.0001)
	require.NoError(t, tx2.Rollback())

	// Disabled increment with order_only keeps exact base amount
	selNoInc := &payment.InstanceSelection{
		InstanceID:  "7",
		ProviderKey: payment.TypeAlipayBill,
		Config:      map[string]string{"matchMode": "order_only", "disableAmountIncrement": "true"},
	}
	tx3, err := client.Tx(ctx)
	require.NoError(t, err)
	gotNoInc, err := svc.allocateAlipayBillPayAmountInTx(ctx, tx3, selNoInc, 100.00)
	require.NoError(t, err)
	require.InDelta(t, 100.00, gotNoInc, 0.0001)
	require.NoError(t, tx3.Rollback())
}

func TestReconcileAlipayBillOrdersMatchingAndDedup(t *testing.T) {
	ctx := context.Background()
	client := newAlipayBillServiceTestClient(t, "alipay_bill_reconcile_test")

	user, err := client.User.Create().
		SetEmail("rec@example.com").
		SetPasswordHash("hash").
		SetUsername("rec-user").
		Save(ctx)
	require.NoError(t, err)

	now := time.Now()
	// Already completed order holding account_log_id "LOG_USED_001"
	_, err = client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(50).
		SetPayAmount(50.00).
		SetFeeRate(0).
		SetRechargeCode("REC-USED").
		SetOutTradeNo("sub2_rec_used").
		SetPaymentType(payment.TypeAlipayBill).
		SetPaymentTradeNo("LOG_USED_001").
		SetProviderInstanceID("8").
		SetProviderKey(payment.TypeAlipayBill).
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusCompleted).
		SetExpiresAt(now.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("kittyapi.xyz").
		Save(ctx)
	require.NoError(t, err)

	ord1, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(50).
		SetPayAmount(50.00).
		SetFeeRate(0).
		SetRechargeCode("REC-1").
		SetOutTradeNo("sub2_rec_1").
		SetPaymentType(payment.TypeAlipayBill).
		SetPaymentTradeNo("").
		SetProviderInstanceID("8").
		SetProviderKey(payment.TypeAlipayBill).
		SetProviderSnapshot(map[string]any{"schema_version": 2, "provider_key": payment.TypeAlipayBill, "merchant_app_id": "2021005171619718"}).
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(now.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("kittyapi.xyz").
		Save(ctx)
	require.NoError(t, err)

	ord2, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(100).
		SetPayAmount(100.01).
		SetFeeRate(0).
		SetRechargeCode("REC-2").
		SetOutTradeNo("sub2_rec_2").
		SetPaymentType(payment.TypeAlipayBill).
		SetPaymentTradeNo("").
		SetProviderInstanceID("8").
		SetProviderKey(payment.TypeAlipayBill).
		SetProviderSnapshot(map[string]any{"schema_version": 2, "provider_key": payment.TypeAlipayBill, "merchant_app_id": "2021005171619718"}).
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(now.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("kittyapi.xyz").
		Save(ctx)
	require.NoError(t, err)

	userRepo := &mockUserRepo{
		getByIDUser: &User{ID: user.ID, Email: user.Email, Username: user.Username, Balance: 0},
	}
	userRepo.updateBalanceFn = func(_ context.Context, id int64, amount float64) error {
		require.Equal(t, user.ID, id)
		userRepo.getByIDUser.Balance += amount
		return nil
	}
	redeemRepo := &paymentOrderLifecycleRedeemRepo{
		codesByCode: map[string]*RedeemCode{
			"REC-1": {ID: 1, Code: "REC-1", Type: RedeemTypeBalance, Value: 50, Status: StatusUnused},
			"REC-2": {ID: 2, Code: "REC-2", Type: RedeemTypeBalance, Value: 100, Status: StatusUnused},
		},
	}
	redeemService := NewRedeemService(redeemRepo, userRepo, nil, nil, nil, client, nil, nil)

	svc := &PaymentService{
		entClient:     client,
		registry:      payment.NewRegistry(),
		redeemService: redeemService,
		userRepo:      userRepo,
	}

	tsStr := now.In(alipayBillCSTZone).Format("2006-01-02 15:04:05")
	fetcher := &stubAlipayBillLogFetcher{
		matchMode: provider.AlipayBillMatchModeOrderOrAmount,
		appID:     "2021005171619718",
		items: []provider.AlipayBillLogItem{
			// Already consumed -> must NOT match ord1
			{AccountLogID: "LOG_USED_001", TransDt: tsStr, TransAmount: "50.00", Direction: "收入", TransMemo: "sub2_rec_1"},
			// Outgoing expense -> must NOT match
			{AccountLogID: "LOG_OUT_002", TransDt: tsStr, TransAmount: "50.00", Direction: "支出", TransMemo: "sub2_rec_1"},
			// Amount-only match for ord2 (no memo)
			{AccountLogID: "LOG_OK_100", TransDt: tsStr, TransAmount: "100.01", Direction: "收入", TransMemo: "收款"},
		},
	}

	recovered, err := svc.reconcileAlipayBillOrdersForFetcher(ctx, fetcher, []*dbent.PaymentOrder{ord1, ord2}, now)
	require.NoError(t, err)
	require.Equal(t, 1, recovered)

	gotOrd1, err := client.PaymentOrder.Get(ctx, ord1.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPending, gotOrd1.Status)

	gotOrd2, err := client.PaymentOrder.Get(ctx, ord2.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, gotOrd2.Status)
	require.Equal(t, "LOG_OK_100", gotOrd2.PaymentTradeNo)
	require.InDelta(t, 100.0, userRepo.getByIDUser.Balance, 0.0001)

	// Now test order_only mode: ord1 should stay PENDING unless memo has sub2_rec_1
	ord1Fresh, err := client.PaymentOrder.Get(ctx, ord1.ID)
	require.NoError(t, err)
	fetcherOrderOnly := &stubAlipayBillLogFetcher{
		matchMode: provider.AlipayBillMatchModeOrderOnly,
		appID:     "2021005171619718",
		items: []provider.AlipayBillLogItem{
			{AccountLogID: "LOG_AMT_ONLY", TransDt: tsStr, TransAmount: "50.00", Direction: "收入", TransMemo: "no-order-no"},
		},
	}
	recovered2, err := svc.reconcileAlipayBillOrdersForFetcher(ctx, fetcherOrderOnly, []*dbent.PaymentOrder{ord1Fresh}, now)
	require.NoError(t, err)
	require.Equal(t, 0, recovered2)

	fetcherOrderOnly.items = append(fetcherOrderOnly.items, provider.AlipayBillLogItem{
		AccountLogID: "LOG_MEMO_MATCH", TransDt: tsStr, TransAmount: "50.00", Direction: "收入", TransMemo: "订单 sub2_rec_1 付款",
	})
	recovered3, err := svc.reconcileAlipayBillOrdersForFetcher(ctx, fetcherOrderOnly, []*dbent.PaymentOrder{ord1Fresh}, now)
	require.NoError(t, err)
	require.Equal(t, 1, recovered3)

	gotOrd1After, err := client.PaymentOrder.Get(ctx, ord1.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, gotOrd1After.Status)
	require.Equal(t, "LOG_MEMO_MATCH", gotOrd1After.PaymentTradeNo)
}
