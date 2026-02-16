package rest

import (
	"context"

	authPkg "tma-backend/pkg/auth"

	"fibarium/go-kit/constants"
)

func (h *Handler) GodClean(ctx context.Context) error {
	if h.cfg.Service.Environment == constants.ServiceEnvironmentProd {
		return nil
	}

	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return authPkg.ErrUnauthorized
	}

	err := h.us.TgApp.CreateGodClean(ctx, session.UserID)
	if err != nil {
		return err
	}

	return nil
}
