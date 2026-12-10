package provider

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const (
	alipayBillDefaultGateway = "https://openapi.alipay.com/gateway.do"
	alipayBillHTTPTimeout    = 15 * time.Second
	alipayBillMaxRespBytes   = 4 << 20 // 4MB
)

const (
	// AlipayBillQRModeFixedQR 展示固定商家收款码，由用户手动输入精确金额。
	AlipayBillQRModeFixedQR = "fixed_qr"
	// AlipayBillQRModePIDAmount 使用 2088 PID 构造 alipays:// 链接，扫码自动带出金额与订单备注。
	AlipayBillQRModePIDAmount = "pid_amount"

	// AlipayBillMatchModeOrderOrAmount 先匹配备注中的订单号，匹配不到时使用金额匹配。
	AlipayBillMatchModeOrderOrAmount = "order_or_amount"
	// AlipayBillMatchModeOrderOnly 仅按账单备注中的订单号匹配（需金额同时一致）。
	AlipayBillMatchModeOrderOnly = "order_only"

	// AlipayBillAdjustInc 金额防撞时向上递增 0.01 元。
	AlipayBillAdjustInc = "inc"
	// AlipayBillAdjustDec 金额防撞时向下递减 0.01 元。
	AlipayBillAdjustDec = "dec"
)

var (
	alipayBillCSTZone    = time.FixedZone("CST", 8*3600)
	alipayBillPIDPattern = regexp.MustCompile(`^2088\d{12}$`)
)

// AlipayBillLogItem 表示支付宝 alipay.data.bill.accountlog.query 返回的单条账务流水。
type AlipayBillLogItem struct {
	AccountLogID    string `json:"account_log_id"`
	AliPayOrderNo   string `json:"alipay_order_no"`
	MerchantOrderNo string `json:"merchant_order_no"`
	TransDt         string `json:"trans_dt"`
	TransAmount     string `json:"trans_amount"`
	Direction       string `json:"direction"`
	TransMemo       string `json:"trans_memo"`
	BizDesc         string `json:"biz_desc"`
	Type            string `json:"type"`
}

// AlipayBill 实现基于支付宝开放平台「商家账单明细查询 (alipay.data.bill.accountlog.query)」的免挂收款服务商。
type AlipayBill struct {
	instanceID            string
	config                map[string]string
	appID                 string
	privateKey            *rsa.PrivateKey
	publicKey             *rsa.PublicKey
	qrMode                string
	qrCodeImage           string
	qrCodeURL             string
	pid                   string
	matchMode             string
	disableAmountInc      bool
	amountAdjustDirection string
	gatewayURL            string
	httpClient            *http.Client
}

// NewAlipayBill 创建并校验一个 AlipayBill 服务商实例。
func NewAlipayBill(instanceID string, config map[string]string) (*AlipayBill, error) {
	if config == nil {
		config = map[string]string{}
	}
	appID := strings.TrimSpace(config["appId"])
	if appID == "" {
		return nil, fmt.Errorf("alipay_bill config missing required key: appId")
	}
	rawPrivKey := strings.TrimSpace(config["privateKey"])
	if rawPrivKey == "" {
		return nil, fmt.Errorf("alipay_bill config missing required key: privateKey")
	}
	privKey, err := parseAlipayRSAPrivateKey(rawPrivKey)
	if err != nil {
		return nil, fmt.Errorf("alipay_bill invalid privateKey: %w", err)
	}

	var pubKey *rsa.PublicKey
	if rawPubKey := strings.TrimSpace(config["publicKey"]); rawPubKey != "" {
		pubKey, err = parseAlipayRSAPublicKey(rawPubKey)
		if err != nil {
			return nil, fmt.Errorf("alipay_bill invalid publicKey: %w", err)
		}
	}

	qrMode := strings.ToLower(strings.TrimSpace(config["qrMode"]))
	if qrMode == "" {
		qrMode = AlipayBillQRModeFixedQR
	}
	if qrMode != AlipayBillQRModeFixedQR && qrMode != AlipayBillQRModePIDAmount {
		return nil, fmt.Errorf("alipay_bill invalid qrMode %q: must be %q or %q", qrMode, AlipayBillQRModeFixedQR, AlipayBillQRModePIDAmount)
	}

	qrCodeImage := strings.TrimSpace(config["qrCodeImage"])
	qrCodeURL := strings.TrimSpace(config["qrCodeUrl"])
	pid := strings.TrimSpace(config["pid"])
	switch qrMode {
	case AlipayBillQRModeFixedQR:
		if qrCodeImage == "" && qrCodeURL == "" {
			return nil, fmt.Errorf("alipay_bill config requires qrCodeImage or qrCodeUrl")
		}
		if qrCodeImage != "" && !isValidAlipayQRImage(qrCodeImage) {
			return nil, fmt.Errorf("alipay_bill qrCodeImage must be a valid image data URL (png/jpeg/webp/gif, <= 1MB)")
		}
		if qrCodeURL != "" && !isValidAlipayQRURL(qrCodeURL) {
			return nil, fmt.Errorf("alipay_bill qrCodeUrl must start with http://, https://, or alipays://")
		}
	case AlipayBillQRModePIDAmount:
		if !alipayBillPIDPattern.MatchString(pid) {
			return nil, fmt.Errorf("alipay_bill pid must be a 16-digit ID starting with 2088")
		}
	}

	matchMode := strings.ToLower(strings.TrimSpace(config["matchMode"]))
	if matchMode == "" {
		matchMode = AlipayBillMatchModeOrderOrAmount
	}
	if matchMode != AlipayBillMatchModeOrderOrAmount && matchMode != AlipayBillMatchModeOrderOnly {
		return nil, fmt.Errorf("alipay_bill invalid matchMode %q", matchMode)
	}

	disableIncRaw := strings.ToLower(strings.TrimSpace(config["disableAmountIncrement"]))
	disableAmountInc := disableIncRaw == "true" || disableIncRaw == "1" || disableIncRaw == "yes"
	if disableAmountInc && matchMode != AlipayBillMatchModeOrderOnly {
		return nil, fmt.Errorf("alipay_bill disableAmountIncrement can only be enabled when matchMode is order_only")
	}

	adjustDir := strings.ToLower(strings.TrimSpace(config["amountAdjustDirection"]))
	if adjustDir == "" {
		adjustDir = AlipayBillAdjustInc
	}
	if adjustDir != AlipayBillAdjustInc && adjustDir != AlipayBillAdjustDec {
		return nil, fmt.Errorf("alipay_bill invalid amountAdjustDirection %q: must be inc or dec", adjustDir)
	}

	gatewayURL := strings.TrimSpace(config["gatewayUrl"])
	if gatewayURL == "" {
		gatewayURL = alipayBillDefaultGateway
	}

	cfgCopy := make(map[string]string, len(config))
	for k, v := range config {
		cfgCopy[k] = v
	}

	return &AlipayBill{
		instanceID:            instanceID,
		config:                cfgCopy,
		appID:                 appID,
		privateKey:            privKey,
		publicKey:             pubKey,
		qrMode:                qrMode,
		qrCodeImage:           qrCodeImage,
		qrCodeURL:             qrCodeURL,
		pid:                   pid,
		matchMode:             matchMode,
		disableAmountInc:      disableAmountInc,
		amountAdjustDirection: adjustDir,
		gatewayURL:            gatewayURL,
		httpClient:            &http.Client{Timeout: alipayBillHTTPTimeout},
	}, nil
}

func (a *AlipayBill) Name() string        { return "AlipayBill" }
func (a *AlipayBill) ProviderKey() string { return payment.TypeAlipayBill }
func (a *AlipayBill) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeAlipayBill, payment.TypeAlipay}
}

func (a *AlipayBill) MerchantIdentityMetadata() map[string]string {
	if a == nil || a.appID == "" {
		return nil
	}
	return map[string]string{"app_id": a.appID}
}

// QRMode 返回当前实例配置的扫码收款模式（fixed_qr 或 pid_amount）。
func (a *AlipayBill) QRMode() string { return a.qrMode }

// MatchMode 返回当前实例配置的订单检查方式（order_or_amount 或 order_only）。
func (a *AlipayBill) MatchMode() string { return a.matchMode }

// ShouldIncrementAmount 返回是否在同金额并发待支付时自动递增/递减实付尾数。
func (a *AlipayBill) ShouldIncrementAmount() bool { return !a.disableAmountInc }

// AmountAdjustDirection 返回金额微调方向（inc 或 dec）。
func (a *AlipayBill) AmountAdjustDirection() string { return a.amountAdjustDirection }

// CreatePayment 生成站内展示用的收款二维码内容，不返回任何外部跳转网页 URL。
func (a *AlipayBill) CreatePayment(_ context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	if a == nil {
		return nil, fmt.Errorf("alipay_bill provider is nil")
	}
	var qrContent string
	switch a.qrMode {
	case AlipayBillQRModePIDAmount:
		qrContent = buildAlipayPIDAmountQRURL(a.pid, req.Amount, req.OrderID)
	default:
		if a.qrCodeImage != "" {
			qrContent = a.qrCodeImage
		} else {
			qrContent = a.qrCodeURL
		}
	}
	return &payment.CreatePaymentResponse{
		QRCode: qrContent,
	}, nil
}

// QueryOrder 对商家账单通道返回等待中；实际销账由 ReconcileAlipayBillOrders / reconcileAlipayBillForOrder 统一拉取账务流水匹配。
func (a *AlipayBill) QueryOrder(_ context.Context, tradeNo string) (*payment.QueryOrderResponse, error) {
	return &payment.QueryOrderResponse{
		TradeNo:  tradeNo,
		Status:   payment.ProviderStatusPending,
		Metadata: a.MerchantIdentityMetadata(),
	}, nil
}

// VerifyNotification 商家账单通道采用后端主动轮询流水，不使用第三方异步 Webhook。
func (a *AlipayBill) VerifyNotification(_ context.Context, _ string, _ map[string]string) (*payment.PaymentNotification, error) {
	return nil, fmt.Errorf("alipay_bill does not support webhook notification")
}

// Refund 商家账单免挂通道不支持线上原路自动退款，请管理员线下处理。
func (a *AlipayBill) Refund(_ context.Context, _ payment.RefundRequest) (*payment.RefundResponse, error) {
	return nil, fmt.Errorf("alipay_bill does not support automatic online refund")
}

// TestConnection 调用最近 15 分钟的商家账单接口验证 AppID、私钥与账单查询权限是否配置正确。
func (a *AlipayBill) TestConnection(ctx context.Context) (int, error) {
	now := time.Now().In(alipayBillCSTZone)
	start := now.Add(-15 * time.Minute)
	end := now.Add(1 * time.Minute)
	items, err := a.QueryAccountLogs(ctx, start, end)
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

// QueryAccountLogs 调用支付宝 alipay.data.bill.accountlog.query 查询 [startTime, endTime) 范围内的账户账务明细。
func (a *AlipayBill) QueryAccountLogs(ctx context.Context, startTime, endTime time.Time) ([]AlipayBillLogItem, error) {
	if a == nil || a.privateKey == nil {
		return nil, fmt.Errorf("alipay_bill provider is not initialized")
	}
	startCST := startTime.In(alipayBillCSTZone)
	endCST := endTime.In(alipayBillCSTZone)
	if !endCST.After(startCST) {
		endCST = startCST.Add(time.Minute)
	}

	var allItems []AlipayBillLogItem
	const maxPages = 5
	for pageNo := 1; pageNo <= maxPages; pageNo++ {
		bizMap := map[string]string{
			"start_time": startCST.Format("2006-01-02 15:04:05"),
			"end_time":   endCST.Format("2006-01-02 15:04:05"),
			"page_no":    fmt.Sprintf("%d", pageNo),
			"page_size":  "2000",
		}
		bizBytes, err := json.Marshal(bizMap)
		if err != nil {
			return nil, fmt.Errorf("marshal biz_content: %w", err)
		}

		params := map[string]string{
			"app_id":      a.appID,
			"method":      "alipay.data.bill.accountlog.query",
			"format":      "JSON",
			"charset":     "utf-8",
			"sign_type":   "RSA2",
			"timestamp":   time.Now().In(alipayBillCSTZone).Format("2006-01-02 15:04:05"),
			"version":     "1.0",
			"biz_content": string(bizBytes),
		}
		sign, err := signAlipayRSA2(params, a.privateKey)
		if err != nil {
			return nil, fmt.Errorf("sign alipay request: %w", err)
		}
		params["sign"] = sign

		items, hasMore, err := a.postBillQuery(ctx, params)
		if err != nil {
			return nil, err
		}
		allItems = append(allItems, items...)
		if !hasMore || len(items) < 2000 {
			break
		}
	}
	return allItems, nil
}

func (a *AlipayBill) postBillQuery(ctx context.Context, params map[string]string) ([]AlipayBillLogItem, bool, error) {
	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.gatewayURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, false, fmt.Errorf("build alipay request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("call alipay gateway: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, alipayBillMaxRespBytes))
	if err != nil {
		return nil, false, fmt.Errorf("read alipay response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("alipay gateway HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(bodyBytes, &envelope); err != nil {
		return nil, false, fmt.Errorf("decode alipay response envelope: %w", err)
	}

	const respField = "alipay_data_bill_accountlog_query_response"
	bizRaw, ok := envelope[respField]
	if !ok || len(bizRaw) == 0 {
		if errRaw, hasErr := envelope["error_response"]; hasErr && len(errRaw) > 0 {
			var apiErr alipayGatewayErrorPayload
			if uErr := json.Unmarshal(errRaw, &apiErr); uErr == nil {
				return nil, false, apiErr.toError()
			}
		}
		return nil, false, fmt.Errorf("alipay response missing %s", respField)
	}

	if a.publicKey != nil {
		var signStr string
		if signRaw, hasSign := envelope["sign"]; hasSign && len(signRaw) > 0 {
			_ = json.Unmarshal(signRaw, &signStr)
		}
		if strings.TrimSpace(signStr) == "" {
			return nil, false, fmt.Errorf("alipay response missing sign for configured publicKey")
		}
		if err := verifyAlipayRSA2(bizRaw, signStr, a.publicKey); err != nil {
			return nil, false, fmt.Errorf("verify alipay response signature: %w", err)
		}
	}

	var parsed struct {
		Code       string              `json:"code"`
		Msg        string              `json:"msg"`
		SubCode    string              `json:"sub_code"`
		SubMsg     string              `json:"sub_msg"`
		TotalSize  string              `json:"total_size"`
		PageSize   string              `json:"page_size"`
		PageNo     string              `json:"page_no"`
		DetailList []AlipayBillLogItem `json:"detail_list"`
	}
	if err := json.Unmarshal(bizRaw, &parsed); err != nil {
		return nil, false, fmt.Errorf("parse alipay bill response: %w", err)
	}
	if parsed.Code != "10000" {
		errPayload := alipayGatewayErrorPayload{
			Code:    parsed.Code,
			Msg:     parsed.Msg,
			SubCode: parsed.SubCode,
			SubMsg:  parsed.SubMsg,
		}
		return nil, false, errPayload.toError()
	}

	return parsed.DetailList, len(parsed.DetailList) >= 2000, nil
}

type alipayGatewayErrorPayload struct {
	Code    string `json:"code"`
	Msg     string `json:"msg"`
	SubCode string `json:"sub_code"`
	SubMsg  string `json:"sub_msg"`
}

func (e alipayGatewayErrorPayload) toError() error {
	if e.SubCode != "" || e.SubMsg != "" {
		return fmt.Errorf("alipay error [%s/%s]: %s (%s)", e.Code, e.SubCode, e.SubMsg, e.Msg)
	}
	return fmt.Errorf("alipay error [%s]: %s", e.Code, e.Msg)
}

func buildAlipayPIDAmountQRURL(pid, amount, orderID string) string {
	bizPayload := struct {
		S string `json:"s"`
		U string `json:"u"`
		A string `json:"a"`
		M string `json:"m"`
	}{
		S: "money",
		U: strings.TrimSpace(pid),
		A: strings.TrimSpace(amount),
		M: strings.TrimSpace(orderID),
	}
	rawJSON, _ := json.Marshal(bizPayload)
	return "alipays://platformapi/startapp?appId=20000123&actionType=scan&biz_data=" + url.QueryEscape(string(rawJSON))
}

func isValidAlipayQRURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "alipays://")
}

func isValidAlipayQRImage(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || len(trimmed) > 1_000_000 {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, prefix := range []string{
		"data:image/png;base64,",
		"data:image/jpeg;base64,",
		"data:image/jpg;base64,",
		"data:image/webp;base64,",
		"data:image/gif;base64,",
	} {
		if strings.HasPrefix(lower, prefix) {
			return len(trimmed) > len(prefix)
		}
	}
	return false
}

func signAlipayRSA2(params map[string]string, privKey *rsa.PrivateKey) (string, error) {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || strings.TrimSpace(v) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(params[k])
	}

	digest := sha256.Sum256([]byte(sb.String()))
	sig, err := rsa.SignPKCS1v15(rand.Reader, privKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func verifyAlipayRSA2(content []byte, signB64 string, pubKey *rsa.PublicKey) error {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signB64))
	if err != nil {
		return err
	}
	digest := sha256.Sum256(content)
	return rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, digest[:], sig)
}

func parseAlipayRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	cleaned := stripPEMAndWhitespace(raw)
	der, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		// Also try raw PEM decoding if caller included PEM headers cleanly.
		if block, _ := pem.Decode([]byte(strings.TrimSpace(raw))); block != nil {
			der = block.Bytes
		} else {
			return nil, fmt.Errorf("base64 decode failed: %w", err)
		}
	}
	if key, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		if rsaKey, ok := key.(*rsa.PrivateKey); ok {
			return rsaKey, nil
		}
		return nil, fmt.Errorf("pkcs8 key is not RSA")
	}
	if rsaKey, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return rsaKey, nil
	}
	return nil, fmt.Errorf("unsupported RSA private key format (expected PKCS#1 or PKCS#8)")
}

func parseAlipayRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	cleaned := stripPEMAndWhitespace(raw)
	der, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		if block, _ := pem.Decode([]byte(strings.TrimSpace(raw))); block != nil {
			der = block.Bytes
		} else {
			return nil, fmt.Errorf("base64 decode failed: %w", err)
		}
	}
	pubAny, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not RSA")
	}
	return rsaPub, nil
}

func stripPEMAndWhitespace(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n")
	var sb strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "-----") {
			continue
		}
		sb.WriteString(trimmed)
	}
	return strings.ReplaceAll(sb.String(), " ", "")
}
