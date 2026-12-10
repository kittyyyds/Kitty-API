package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type APIKeyQueueAuthRejectedError struct {
	Err error
}

func NewAPIKeyQueueAuthRejected(err error) *APIKeyQueueAuthRejectedError {
	return &APIKeyQueueAuthRejectedError{Err: err}
}

func (e *APIKeyQueueAuthRejectedError) Error() string {
	if e == nil || e.Err == nil {
		return "API key authentication changed while waiting"
	}
	return e.Err.Error()
}

func (e *APIKeyQueueAuthRejectedError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type APIKeyQueueAuthRevalidator func(ctx context.Context) (int, error)

type apiKeyQueueAuthRevalidatorKey struct{}

func WithAPIKeyQueueAuthRevalidator(ctx context.Context, revalidator APIKeyQueueAuthRevalidator) context.Context {
	if ctx == nil || revalidator == nil {
		return ctx
	}
	return context.WithValue(ctx, apiKeyQueueAuthRevalidatorKey{}, revalidator)
}

func apiKeyQueueAuthRevalidatorFromContext(ctx context.Context) APIKeyQueueAuthRevalidator {
	if ctx == nil {
		return nil
	}
	revalidator, _ := ctx.Value(apiKeyQueueAuthRevalidatorKey{}).(APIKeyQueueAuthRevalidator)
	return revalidator
}

// CheckGroupAntiDistillation uses the effective customer billing group and
// never changes the upstream account state or routes to a more expensive group.
func (s *APIKeyService) CheckGroupAntiDistillation(ctx context.Context, key *APIKey) (time.Duration, error) {
	if s == nil || s.groupAntiDistillation == nil || key == nil || key.Group == nil || !SupportsGroupAntiDistillation(key.Group.Platform) {
		return 0, nil
	}
	return s.groupAntiDistillation.Check(ctx, GroupAntiDistillationScope{UserID: key.UserID, GroupID: key.Group.ID, Model: groupAntiDistillationModel(ctx)})
}

// WithGroupAntiDistillationAdmission preserves the existing fresh auth check,
// then rechecks the non-stream pause before queue admission. Streaming ingress
// never installs this callback.
func WithGroupAntiDistillationAdmission(ctx context.Context, check func(context.Context) (time.Duration, error)) context.Context {
	previous := apiKeyQueueAuthRevalidatorFromContext(ctx)
	if previous == nil || check == nil {
		return ctx
	}
	return WithAPIKeyQueueAuthRevalidator(ctx, func(ctx context.Context) (int, error) {
		limit, err := previous(ctx)
		if err != nil {
			return limit, err
		}
		remaining, err := check(ctx)
		// Cache outages fail open; the ingress check logs the failure. Never
		// turn unavailable statistics into a customer suspension.
		if err == nil && remaining > 0 {
			return 0, NewAPIKeyQueueAuthRejected(infraerrors.New(429, "group_anti_distillation_paused", "零缓存保护已暂停此分组的新请求，请在暂停结束后重试"))
		}
		return limit, nil
	})
}
