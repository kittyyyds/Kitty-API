//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type freePlanAttemptRepo struct {
	openAIRecoveryRepo
}

func (*freePlanAttemptRepo) ApplyOpenAIFreePlanIfUnchanged(context.Context, *Account) (bool, error) {
	return true, nil
}

func TestOpenAIFreePlanAttemptDoesNotReadUnsupportedRepository(t *testing.T) {
	// Unimplemented embedded methods panic if the optional observer reads them.
	repo := &mockAccountRepoForPlatform{}
	svc := &OpenAIGatewayService{accountRepo: repo}
	account := &Account{ID: 904, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	headers := http.Header{"Authorization": []string{"Bearer sent"}}
	require.Nil(t, svc.openAIFreePlanAttemptAccount(context.Background(), account, headers))
}

func TestOpenAIFreePlanAttemptTracksOnlyMatching200And429(t *testing.T) {
	account := &Account{ID: 901, Platform: PlatformOpenAI, Type: AccountTypeSetupToken,
		Credentials: map[string]any{"access_token": "test-token", "chatgpt_account_id": "workspace"}}
	for _, tc := range []struct {
		name              string
		status            int
		mutate            func(*http.Request)
		tracked, accepted bool
	}{
		{"SSE 200", 200, nil, true, true},
		{"quota 429", 429, nil, true, true},
		{"401 is unrelated", 401, nil, false, false},
		{"403 is unrelated", 403, nil, false, false},
		{"different token", 429, func(r *http.Request) { r.Header.Set("Authorization", "Bearer different") }, true, false},
		{"different workspace", 429, func(r *http.Request) { r.Header.Set("chatgpt-account-id", "other") }, true, false},
		{"different endpoint", 429, func(r *http.Request) { r.URL.Path = "/redirected" }, true, false},
		{"different authority", 429, func(r *http.Request) { r.Host = "other.example" }, true, false},
		{"different method", 429, func(r *http.Request) { r.Method = http.MethodGet }, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "https://chatgpt.com/backend-api/codex/responses", nil)
			request.Header.Set("Authorization", "Bearer test-token")
			request.Header.Set("chatgpt-account-id", "workspace")
			final := request.Clone(request.Context())
			if tc.mutate != nil {
				tc.mutate(final)
			}
			response := &http.Response{StatusCode: tc.status, Request: final}
			markOpenAIInferenceAuthAttempt(response, request, account)
			attempt, tracked := openAIInferenceHTTPAttempt(response)
			require.Equal(t, tc.tracked, tracked)
			if tc.accepted {
				require.Same(t, account, attempt.account)
			} else {
				require.Nil(t, attempt.account)
			}
		})
	}
}

func TestOpenAIFreePlanAttemptReloadsOnlyMatchingCredentialOwner(t *testing.T) {
	proxy := int64(7)
	selected := &Account{ID: 902, Platform: PlatformOpenAI, Type: AccountTypeOAuth, ProxyID: &proxy,
		Credentials: map[string]any{"access_token": "selected", "chatgpt_account_id": "workspace"}}
	for _, tc := range []struct {
		name    string
		mutate  func(*Account)
		readErr error
		want    bool
	}{
		{"rotated token same owner", nil, nil, true},
		{"different account", func(a *Account) { a.ID++ }, nil, false},
		{"different type", func(a *Account) { a.Type = AccountTypeAPIKey }, nil, false},
		{"different platform", func(a *Account) { a.Platform = PlatformGrok }, nil, false},
		{"different proxy", func(a *Account) { p := int64(8); a.ProxyID = &p }, nil, false},
		{"different workspace", func(a *Account) { a.Credentials["chatgpt_account_id"] = "other" }, nil, false},
		{"token rotated again", func(a *Account) { a.Credentials["access_token"] = "newer" }, nil, false},
		{"read fails closed", nil, errors.New("synthetic read failure"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			latest := snapshotOAuthRefreshAccount(selected)
			latest.Credentials["access_token"] = "sent"
			if tc.mutate != nil {
				tc.mutate(latest)
			}
			repo := &freePlanAttemptRepo{openAIRecoveryRepo: openAIRecoveryRepo{account: latest, readErr: tc.readErr}}
			svc := &OpenAIGatewayService{accountRepo: repo}
			headers := http.Header{}
			headers.Set("Authorization", "Bearer sent")
			headers.Set("chatgpt-account-id", "workspace")
			attempt := svc.openAIFreePlanAttemptAccount(context.Background(), selected, headers)
			if !tc.want {
				require.Nil(t, attempt)
				return
			}
			require.NotNil(t, attempt)
			require.Equal(t, "sent", attempt.GetOpenAIAccessToken())
			latest.Credentials["access_token"] = "after-send"
			require.Equal(t, "sent", attempt.GetOpenAIAccessToken())
			require.Equal(t, "selected", selected.GetOpenAIAccessToken())
		})
	}
}

func TestOpenAIFreePlanAttemptRejectsTransportInPlaceMutation(t *testing.T) {
	account := &Account{ID: 903, Platform: PlatformOpenAI, Type: AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "test-token", "plan_type": "plus"}}
	upstream := &agQueuedHTTPUpstreamStub{
		responses: []*http.Response{{StatusCode: http.StatusTooManyRequests}},
		onCall: func(r *http.Request, stub *agQueuedHTTPUpstreamStub) {
			r.URL.Path = "/redirected"
			stub.responses[0].Request = r
		},
	}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	request := httptest.NewRequest(http.MethodPost, "https://chatgpt.com/backend-api/codex/responses", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	response, err := svc.doOpenAIUpstreamOnce(request, "", account)
	require.NoError(t, err)
	attempt, tracked := openAIInferenceHTTPAttempt(response)
	require.True(t, tracked)
	require.Nil(t, attempt.account)
}
