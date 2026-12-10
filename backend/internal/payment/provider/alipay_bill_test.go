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
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

func generateTestAlipayRSAKeys(t *testing.T) (privPKCS8B64 string, privPKCS1B64 string, pubB64 string, priv *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	pkcs1 := x509.MarshalPKCS1PrivateKey(key)
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("marshal pubkey: %v", err)
	}
	return base64.StdEncoding.EncodeToString(pkcs8),
		base64.StdEncoding.EncodeToString(pkcs1),
		base64.StdEncoding.EncodeToString(pubDER),
		key
}

func TestNewAlipayBillValidation(t *testing.T) {
	privPKCS8, privPKCS1, pubB64, _ := generateTestAlipayRSAKeys(t)

	if _, err := NewAlipayBill("1", map[string]string{"privateKey": privPKCS8}); err == nil {
		t.Fatal("expected error when appId is missing")
	}
	if _, err := NewAlipayBill("1", map[string]string{"appId": "2021005171619718"}); err == nil {
		t.Fatal("expected error when privateKey is missing")
	}
	if _, err := NewAlipayBill("1", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"qrMode":     "fixed_qr",
	}); err == nil {
		t.Fatal("expected error when both qrCodeImage and qrCodeUrl missing for fixed_qr")
	}
	if _, err := NewAlipayBill("1", map[string]string{
		"appId":       "2021005171619718",
		"privateKey":  privPKCS8,
		"qrMode":      "fixed_qr",
		"qrCodeImage": "data:text/plain;base64,Zm9v",
	}); err == nil {
		t.Fatal("expected error for invalid qrCodeImage mime prefix")
	}
	imgProv, err := NewAlipayBill("1", map[string]string{
		"appId":       "2021005171619718",
		"privateKey":  privPKCS8,
		"qrCodeImage": "data:image/png;base64,iVBORw0KGgo=",
	})
	if err != nil {
		t.Fatalf("expected qrCodeImage-only fixed_qr to succeed, got: %v", err)
	}
	imgResp, err := imgProv.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "ORD_IMG_1",
		Amount:  "10.00",
	})
	if err != nil || imgResp.QRCode != "data:image/png;base64,iVBORw0KGgo=" || imgResp.PayURL != "" {
		t.Fatalf("unexpected imgResp: %+v, err=%v", imgResp, err)
	}
	if _, err := NewAlipayBill("1", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"qrMode":     "pid_amount",
		"pid":        "12345",
	}); err == nil {
		t.Fatal("expected error for invalid pid")
	}
	if _, err := NewAlipayBill("1", map[string]string{
		"appId":                  "2021005171619718",
		"privateKey":             privPKCS8,
		"qrMode":                 "fixed_qr",
		"qrCodeUrl":              "https://qr.alipay.com/tsx12345",
		"matchMode":              "order_or_amount",
		"disableAmountIncrement": "true",
	}); err == nil {
		t.Fatal("expected error when disableAmountIncrement=true with order_or_amount")
	}

	p1, err := NewAlipayBill("1", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS1,
		"qrMode":     "fixed_qr",
		"qrCodeUrl":  "https://qr.alipay.com/tsx12345",
	})
	if err != nil {
		t.Fatalf("unexpected error for fixed_qr PKCS1: %v", err)
	}
	if p1.ProviderKey() != payment.TypeAlipayBill || !p1.ShouldIncrementAmount() {
		t.Fatalf("unexpected provider properties: key=%s inc=%v", p1.ProviderKey(), p1.ShouldIncrementAmount())
	}

	p2, err := NewAlipayBill("2", map[string]string{
		"appId":                  "2021005171619718",
		"privateKey":             privPKCS8,
		"publicKey":              pubB64,
		"qrMode":                 "pid_amount",
		"pid":                    "2088123456789012",
		"matchMode":              "order_only",
		"disableAmountIncrement": "true",
	})
	if err != nil {
		t.Fatalf("unexpected error for pid_amount: %v", err)
	}
	if p2.ShouldIncrementAmount() {
		t.Fatal("expected ShouldIncrementAmount()=false when disableAmountIncrement=true and matchMode=order_only")
	}
}

func TestAlipayBillCreatePaymentModes(t *testing.T) {
	privPKCS8, _, _, _ := generateTestAlipayRSAKeys(t)

	fixedProv, err := NewAlipayBill("1", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"qrMode":     AlipayBillQRModeFixedQR,
		"qrCodeUrl":  "https://qr.alipay.com/tsx998877",
	})
	if err != nil {
		t.Fatalf("NewAlipayBill fixed: %v", err)
	}
	fixedResp, err := fixedProv.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "ORD20261205001",
		Amount:  "100.01",
	})
	if err != nil {
		t.Fatalf("CreatePayment fixed: %v", err)
	}
	if fixedResp.PayURL != "" || fixedResp.QRCode != "https://qr.alipay.com/tsx998877" {
		t.Fatalf("unexpected fixedResp: %+v", fixedResp)
	}

	pidProv, err := NewAlipayBill("2", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"qrMode":     AlipayBillQRModePIDAmount,
		"pid":        "2088123456789012",
	})
	if err != nil {
		t.Fatalf("NewAlipayBill pid: %v", err)
	}
	pidResp, err := pidProv.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "ORD20261205002",
		Amount:  "50.00",
	})
	if err != nil {
		t.Fatalf("CreatePayment pid: %v", err)
	}
	if pidResp.PayURL != "" || !strings.HasPrefix(pidResp.QRCode, "alipays://platformapi/startapp?appId=20000123") {
		t.Fatalf("unexpected pidResp: %+v", pidResp)
	}
	parsedURL, err := url.Parse(pidResp.QRCode)
	if err != nil {
		t.Fatalf("parse pid QR url: %v", err)
	}
	var biz map[string]string
	if err := json.Unmarshal([]byte(parsedURL.Query().Get("biz_data")), &biz); err != nil {
		t.Fatalf("unmarshal biz_data: %v", err)
	}
	if biz["u"] != "2088123456789012" || biz["a"] != "50.00" || biz["m"] != "ORD20261205002" {
		t.Fatalf("unexpected biz_data: %+v", biz)
	}
}

func TestAlipayBillQueryAccountLogsAndVerifySign(t *testing.T) {
	privPKCS8, _, pubB64, alipayKey := generateTestAlipayRSAKeys(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if r.Form.Get("method") != "alipay.data.bill.accountlog.query" {
			t.Fatalf("unexpected method: %s", r.Form.Get("method"))
		}
		// Verify app request RSA2 signature using the same keypair.
		reqParams := make(map[string]string)
		var keys []string
		for k := range r.Form {
			if k == "sign" || r.Form.Get(k) == "" {
				continue
			}
			reqParams[k] = r.Form.Get(k)
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var sb strings.Builder
		for i, k := range keys {
			if i > 0 {
				sb.WriteByte('&')
			}
			sb.WriteString(k + "=" + reqParams[k])
		}
		d := sha256.Sum256([]byte(sb.String()))
		sigBytes, err := base64.StdEncoding.DecodeString(r.Form.Get("sign"))
		if err != nil {
			t.Fatalf("decode req sign: %v", err)
		}
		if err := rsa.VerifyPKCS1v15(&alipayKey.PublicKey, crypto.SHA256, d[:], sigBytes); err != nil {
			t.Fatalf("verify request RSA2 signature failed: %v", err)
		}

		bizJSON := `{"code":"10000","msg":"Success","detail_list":[{"account_log_id":"1001","alipay_order_no":"2026120522001","trans_dt":"2026-12-05 14:20:00","trans_amount":"100.01","direction":"收入","trans_memo":"ORD20261205001"}]}`
		respDigest := sha256.Sum256([]byte(bizJSON))
		respSig, err := rsa.SignPKCS1v15(rand.Reader, alipayKey, crypto.SHA256, respDigest[:])
		if err != nil {
			t.Fatalf("sign mock resp: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"alipay_data_bill_accountlog_query_response":` + bizJSON + `,"sign":"` + base64.StdEncoding.EncodeToString(respSig) + `"}`))
	}))
	defer srv.Close()

	// Without publicKey (matches user screenshot)
	provNoPub, err := NewAlipayBill("1", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"qrMode":     AlipayBillQRModeFixedQR,
		"qrCodeUrl":  "https://qr.alipay.com/tsx123",
		"gatewayUrl": srv.URL,
	})
	if err != nil {
		t.Fatalf("NewAlipayBill no pub: %v", err)
	}
	count, err := provNoPub.TestConnection(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("TestConnection got (%d, %v), want (1, nil)", count, err)
	}

	// With publicKey signature verification enabled
	provWithPub, err := NewAlipayBill("2", map[string]string{
		"appId":      "2021005171619718",
		"privateKey": privPKCS8,
		"publicKey":  pubB64,
		"qrMode":     AlipayBillQRModeFixedQR,
		"qrCodeUrl":  "https://qr.alipay.com/tsx123",
		"gatewayUrl": srv.URL,
	})
	if err != nil {
		t.Fatalf("NewAlipayBill with pub: %v", err)
	}
	items, err := provWithPub.QueryAccountLogs(context.Background(), time.Now().Add(-time.Hour), time.Now())
	if err != nil || len(items) != 1 || items[0].AccountLogID != "1001" || items[0].TransAmount != "100.01" {
		t.Fatalf("QueryAccountLogs got (%+v, %v)", items, err)
	}
}
