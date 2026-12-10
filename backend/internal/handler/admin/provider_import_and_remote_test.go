//go:build unit

package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubCS1ProviderStore struct {
	records        []providerRecord
	boundWalletID  int64
	boundAccountID int64
}

func (s *stubCS1ProviderStore) CS1UserBalance(context.Context) (float64, error) { return 0, nil }

func (s *stubCS1ProviderStore) LoadProviderRecords(_ context.Context, out any) error {
	raw, err := json.Marshal(s.records)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (s *stubCS1ProviderStore) SaveCS1Provider(_ context.Context, _ string, _ int64, record any, out any) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	if out != nil {
		_ = json.Unmarshal(raw, out)
	}
	return nil
}

func (s *stubCS1ProviderStore) DeleteCS1Provider(context.Context, string, int64) error { return nil }

func (s *stubCS1ProviderStore) BindCS1ProviderAccount(_ context.Context, walletID, accountID int64) error {
	s.boundWalletID = walletID
	s.boundAccountID = accountID
	return nil
}

type plainProviderEncryptor struct{}

func (plainProviderEncryptor) Encrypt(plaintext string) (string, error) { return plaintext, nil }
func (plainProviderEncryptor) Decrypt(ciphertext string) (string, error) {
	return ciphertext, nil
}

type captureCreateAdminService struct {
	*stubAdminService
	lastCreateInput *service.CreateAccountInput
	proxy           *service.Proxy
}

func (s *captureCreateAdminService) CreateAccount(_ context.Context, input *service.CreateAccountInput) (*service.Account, error) {
	s.lastCreateInput = input
	return &service.Account{
		ID:          701,
		Name:        input.Name,
		Platform:    input.Platform,
		Type:        input.Type,
		Credentials: input.Credentials,
		Extra:       input.Extra,
		Status:      service.StatusActive,
	}, nil
}

func (s *captureCreateAdminService) GetProxy(_ context.Context, id int64) (*service.Proxy, error) {
	if s.proxy != nil && s.proxy.ID == id {
		return s.proxy, nil
	}
	return nil, service.ErrProxyNotFound
}

type captureUpstreamHTTP struct {
	requests     []*http.Request
	proxyURLs    []string
	body         string
}

func (u *captureUpstreamHTTP) Do(req *http.Request, proxyURL string, _ int64, _ int) (*http.Response, error) {
	u.requests = append(u.requests, req.Clone(context.Background()))
	u.proxyURLs = append(u.proxyURLs, proxyURL)
	body := u.body
	if strings.Contains(req.URL.Host, "models.dev") {
		body = `{}`
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func (u *captureUpstreamHTTP) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxyURL, accountID, accountConcurrency)
}

func newFakeSub2APIProviderServer(t *testing.T, keySecret string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/keys", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dash-token-1" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"message":"unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"code": 0,
			"data": map[string]any{
				"items": []map[string]any{
					{
						"id":       42,
						"name":     "[Kitty]OpenAI-Key",
						"key":      keySecret,
						"status":   "active",
						"group_id": 9,
						"group": map[string]any{
							"id":              9,
							"name":            "OpenAI-0.9x",
							"platform":        "openai",
							"rate_multiplier": 0.9,
						},
					},
				},
				"total": 1,
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	return httptest.NewTLSServer(mux)
}

func TestSyncUpstreamModelsPreview_ProviderImportResolvesSecretAndProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secretKey = "sk-provider-resolved-live-secret"
	srv := newFakeSub2APIProviderServer(t, secretKey)
	defer srv.Close()

	prevClient := providerSessionHTTPClient
	providerSessionHTTPClient = func() (*http.Client, error) { return srv.Client(), nil }
	t.Cleanup(func() { providerSessionHTTPClient = prevClient })

	tokenSecret, err := encodeProviderToken("dash-token-1", "", "Bearer")
	require.NoError(t, err)

	store := &stubCS1ProviderStore{
		records: []providerRecord{
			{
				ID:              "prov12345678901234567890",
				WalletID:        88,
				Name:            "Tosky",
				SiteType:        "sub2api",
				BaseURL:         srv.URL,
				AuthMode:        "token",
				SecretEncrypted: tokenSecret,
				Status:          "connected",
			},
		},
	}
	adminSvc := &captureCreateAdminService{
		stubAdminService: newStubAdminService(),
		proxy:            &service.Proxy{ID: 5, Protocol: "http", Host: "127.0.0.1", Port: 8081},
	}
	upstream := &captureUpstreamHTTP{
		body: `{"object":"list","data":[{"id":"gpt-5.4"},{"id":"gpt-5.4-mini"}]}`,
	}
	accountTestSvc := service.NewAccountTestService(
		nil, nil, nil, nil, nil, upstream,
		&config.Config{Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{Enabled: false}}},
		nil,
	)
	handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, accountTestSvc, nil, nil, nil, nil, nil)
	handler.providerSettings = store
	handler.providerEncryptor = plainProviderEncryptor{}

	router := gin.New()
	router.POST("/api/v1/admin/accounts/models/sync-upstream-preview", handler.SyncUpstreamModelsPreview)

	// 1. Provider import with empty api_key succeeds and resolves secret + proxy server-side.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/models/sync-upstream-preview", bytes.NewBufferString(`{
		"platform":"openai",
		"type":"apikey",
		"api_key":"",
		"provider_id":"prov12345678901234567890",
		"provider_key_id":"42",
		"proxy_id":5
	}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), secretKey)
	require.Contains(t, rec.Body.String(), "gpt-5.4")
	require.NotEmpty(t, upstream.requests)
	require.Equal(t, srv.URL+"/v1/models", upstream.requests[0].URL.String())
	require.Equal(t, "Bearer "+secretKey, upstream.requests[0].Header.Get("Authorization"))
	require.Equal(t, "http://127.0.0.1:8081", upstream.proxyURLs[0])

	// 2. Providing both manual api_key and provider_id is rejected with conflict.
	recConflict := httptest.NewRecorder()
	reqConflict := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/models/sync-upstream-preview", bytes.NewBufferString(`{
		"platform":"openai",
		"type":"apikey",
		"api_key":"sk-manual",
		"provider_id":"prov12345678901234567890",
		"provider_key_id":"42"
	}`))
	reqConflict.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recConflict, reqConflict)
	require.Equal(t, http.StatusBadRequest, recConflict.Code)
	require.Contains(t, recConflict.Body.String(), "PROVIDER_BINDING_CONFLICT")

	// 3. Missing both manual api_key and provider selection is rejected.
	recMissing := httptest.NewRecorder()
	reqMissing := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/models/sync-upstream-preview", bytes.NewBufferString(`{
		"platform":"openai",
		"type":"apikey",
		"api_key":""
	}`))
	reqMissing.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recMissing, reqMissing)
	require.Equal(t, http.StatusBadRequest, recMissing.Code)
}

func TestAccountCreate_ProviderImportResolvesCredentialsAndBindsWallet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secretKey = "sk-provider-create-secret"
	srv := newFakeSub2APIProviderServer(t, secretKey)
	defer srv.Close()

	prevClient := providerSessionHTTPClient
	providerSessionHTTPClient = func() (*http.Client, error) { return srv.Client(), nil }
	t.Cleanup(func() { providerSessionHTTPClient = prevClient })

	tokenSecret, err := encodeProviderToken("dash-token-1", "", "Bearer")
	require.NoError(t, err)

	store := &stubCS1ProviderStore{
		records: []providerRecord{
			{
				ID:              "prov12345678901234567890",
				WalletID:        99,
				Name:            "Tosky",
				SiteType:        "sub2api",
				BaseURL:         srv.URL,
				AuthMode:        "token",
				SecretEncrypted: tokenSecret,
				Status:          "connected",
			},
		},
	}
	adminSvc := &captureCreateAdminService{stubAdminService: newStubAdminService()}
	handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	handler.providerSettings = store
	handler.providerEncryptor = plainProviderEncryptor{}

	router := gin.New()
	router.POST("/api/v1/admin/accounts", handler.Create)

	// 1. Provider import with empty credentials map resolves secret, writes provider_binding, and binds wallet.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts", bytes.NewBufferString(`{
		"name":"Tosky · [Kitty]OpenAI-Key",
		"platform":"openai",
		"type":"apikey",
		"provider_id":"prov12345678901234567890",
		"provider_key_id":"42",
		"credentials":{}
	}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotNil(t, adminSvc.lastCreateInput)
	require.Equal(t, secretKey, adminSvc.lastCreateInput.Credentials["api_key"])
	require.Equal(t, srv.URL, adminSvc.lastCreateInput.Credentials["base_url"])
	binding, ok := adminSvc.lastCreateInput.Extra[providerKeyBindingExtraKey].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "prov12345678901234567890", binding["provider_id"])
	require.Equal(t, int64(99), binding["wallet_id"])
	require.Equal(t, "42", binding["key_id"])
	require.Equal(t, int64(99), store.boundWalletID)
	require.Equal(t, int64(701), store.boundAccountID)

	// 2. Manual create with empty credentials map is still rejected.
	recManual := httptest.NewRecorder()
	reqManual := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts", bytes.NewBufferString(`{
		"name":"Manual Empty",
		"platform":"openai",
		"type":"apikey",
		"credentials":{}
	}`))
	reqManual.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recManual, reqManual)
	require.Equal(t, http.StatusBadRequest, recManual.Code)
}

func TestProviderRemote_ErrorClassificationTokenCleaningAndIPOrdering(t *testing.T) {
	// Token cleaning strips quotes and accidental Bearer prefix.
	encoded, err := encodeProviderToken(`"Bearer eyJ-access-123"`, `'eyJ-refresh-456'`, "")
	require.NoError(t, err)
	decoded, err := decodeProviderToken(encoded)
	require.NoError(t, err)
	require.Equal(t, "eyJ-access-123", decoded.AccessToken)
	require.Equal(t, "eyJ-refresh-456", decoded.RefreshToken)
	require.Equal(t, "Bearer", decoded.TokenType)

	// IP ordering places IPv4 ahead of IPv6 without dropping IPv6.
	ordered := orderProviderIPs([]netip.Addr{
		netip.MustParseAddr("2606:4700:4700::1111"),
		netip.MustParseAddr("1.1.1.1"),
		netip.MustParseAddr("2606:4700:4700::1001"),
		netip.MustParseAddr("8.8.8.8"),
	})
	require.Equal(t, []netip.Addr{
		netip.MustParseAddr("1.1.1.1"),
		netip.MustParseAddr("8.8.8.8"),
		netip.MustParseAddr("2606:4700:4700::1111"),
		netip.MustParseAddr("2606:4700:4700::1001"),
	}, ordered)

	cases := []struct {
		name       string
		status     int
		headers    map[string]string
		body       string
		wantErr    error
		wantSubstr string
	}{
		{
			name:    "turnstile_400",
			status:  http.StatusBadRequest,
			body:    `{"code":400,"message":"turnstile verification failed","reason":"TURNSTILE_VERIFICATION_FAILED"}`,
			wantErr: errProviderTurnstile,
		},
		{
			name:    "chinese_captcha_200_false",
			status:  http.StatusOK,
			body:    `{"success":false,"message":"图形验证码错误，请重试"}`,
			wantErr: errProviderCaptcha,
		},
		{
			name:    "cloudflare_waf_html_403",
			status:  http.StatusForbidden,
			headers: map[string]string{"Cf-Mitigated": "challenge", "Content-Type": "text/html"},
			body:    `<html><title>Just a moment...</title><div id="cf-browser-verification"></div></html>`,
			wantErr: errProviderChallenge,
		},
		{
			name:    "two_factor_message",
			status:  http.StatusBadRequest,
			body:    `{"code":400,"message":"2FA verification code required"}`,
			wantErr: errProviderTwoFactor,
		},
		{
			name:    "auth_error_400",
			status:  http.StatusBadRequest,
			body:    `{"code":400,"message":"Invalid email or password"}`,
			wantErr: errProviderAuthentication,
		},
		{
			name:       "application_refusal_400_surfaces_message",
			status:     http.StatusBadRequest,
			body:       `{"code":400,"message":"Account is suspended by site admin"}`,
			wantSubstr: "Account is suspended by site admin",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				for k, v := range tc.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			remote := providerRemote{client: srv.Client(), base: srv.URL}
			_, reqErr := remote.request(context.Background(), http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "a@b.c", "password": "p"})
			require.Error(t, reqErr)
			if tc.wantErr != nil {
				require.ErrorIs(t, reqErr, tc.wantErr)
			}
			if tc.wantSubstr != "" {
				require.Contains(t, providerPublicError(reqErr), tc.wantSubstr)
			}
		})
	}

	// HTTP 200 with code=200 succeeds.
	srv200 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":{"balance":12.5}}`))
	}))
	defer srv200.Close()
	remote := providerRemote{client: srv200.Client(), base: srv200.URL}
	data, reqErr := remote.request(context.Background(), http.MethodGet, "/api/v1/user/profile", nil)
	require.NoError(t, reqErr)
	require.Equal(t, 12.5, data["balance"])

	// Sub2API probe still succeeds with balance when /api/v1/usage/dashboard/stats is unavailable (404).
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/user/profile", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer dash-ok", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"balance":88.25,"total_recharged":100}}`))
	})
	mux.HandleFunc("/api/v1/usage/dashboard/stats", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"message":"not found"}`))
	})
	statsSrv := httptest.NewServer(mux)
	defer statsSrv.Close()
	tokenJSON, err := encodeProviderToken("dash-ok", "", "Bearer")
	require.NoError(t, err)
	probeRes, probeErr := probeProviderAccount(context.Background(), providerRecord{
		SiteType: "sub2api",
		BaseURL:  statsSrv.URL,
		AuthMode: "token",
	}, tokenJSON, statsSrv.Client())
	require.NoError(t, probeErr)
	require.NotNil(t, probeRes.metrics.Balance)
	require.Equal(t, 88.25, *probeRes.metrics.Balance)
	require.Nil(t, probeRes.metrics.TodaySpend)
	require.Nil(t, probeRes.metrics.TotalSpend)
}
