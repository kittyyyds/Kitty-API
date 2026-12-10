package service

import (
	"context"
	"net/http"
)

// Keep Free-plan evidence tied to the credential actually sent. This is only
// request provenance; it does not add the upstream Tibo/inference-401 policy.
type openAIInferenceAttemptKey struct{}

type openAIInferenceAttempt struct {
	account *Account
}

func markOpenAIInferenceAuthAttempt(response *http.Response, request *http.Request, account *Account) {
	if response == nil || response.Request == nil {
		return
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusTooManyRequests {
		return
	}
	if account != nil && (request == nil || !openAIInferenceBearerMatches(account, request.Header) ||
		!sameOpenAIResponsesAuthAttempt(request, response.Request, request.Header.Get("Authorization"))) {
		account = nil
	}
	response.Request = response.Request.WithContext(context.WithValue(response.Request.Context(),
		openAIInferenceAttemptKey{}, openAIInferenceAttempt{account: account}))
}

func openAIInferenceHTTPAttempt(response *http.Response) (openAIInferenceAttempt, bool) {
	if response == nil || response.Request == nil {
		return openAIInferenceAttempt{}, false
	}
	attempt, ok := response.Request.Context().Value(openAIInferenceAttemptKey{}).(openAIInferenceAttempt)
	return attempt, ok
}

func openAIInferenceBearerMatches(account *Account, headers http.Header) bool {
	if !account.IsOpenAIOAuthLike() {
		return false
	}
	token := account.GetOpenAIAccessToken()
	if token == "" || headers.Get("Authorization") != "Bearer "+token {
		return false
	}
	workspace := account.GetChatGPTAccountID()
	return workspace == "" || headers.Get("chatgpt-account-id") == workspace
}

func (s *OpenAIGatewayService) openAIFreePlanAttemptAccount(ctx context.Context, account *Account, headers http.Header) *Account {
	if !account.IsOpenAIOAuthLike() {
		return nil
	}
	if openAIInferenceBearerMatches(account, headers) {
		return snapshotOAuthRefreshAccount(account)
	}
	if s == nil || s.accountRepo == nil {
		return nil
	}
	// A repository without the guarded writer cannot use this evidence. Keep
	// existing transports free of an otherwise unnecessary credential read.
	if _, supported := s.accountRepo.(OpenAIFreePlanRepository); !supported {
		return nil
	}
	latest, err := s.accountRepo.GetByID(ctx, account.ID)
	if err != nil || latest == nil || latest.ID != account.ID || latest.Platform != account.Platform ||
		latest.Type != account.Type || valueOrZero(latest.ProxyID) != valueOrZero(account.ProxyID) || !openAIInferenceBearerMatches(latest, headers) {
		return nil
	}
	return snapshotOAuthRefreshAccount(latest)
}
