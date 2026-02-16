package auth

import (
	"context"

	"tma-backend/internal/domain"
)

type CtxUserSession struct{}

var CtxUserSessionKey CtxUserSession

func CtxWithSessionUser(ctx context.Context, session *domain.UserSession) context.Context {
	return context.WithValue(ctx, CtxUserSessionKey, session)
}

func GetSessionUser(ctx context.Context) *domain.UserSession {
	v := ctx.Value(CtxUserSessionKey)
	if s, ok := v.(*domain.UserSession); ok {
		return s
	}
	return nil
}
