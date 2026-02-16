package rest

import (
	"context"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"
)

func (h *Handler) SavePreparedInlineMessage(ctx context.Context, req *rest.SavePreparedInlineMessageReq) (*rest.SavePreparedInlineMessageOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	id, err := h.us.TgApp.SavePreparedInlineMessage(ctx, domain.SavePreparedInlineMessageReq{
		UserID:       session.UserID,
		PhotoURL:     req.PhotoURL,
		ThumbnailURL: req.ThumbnailURL,
		Title:        req.Title,
		Caption:      req.Caption,
		ButtonText:   req.ButtonText.Value,
		ButtonURL:    req.ButtonURL.Value,
	})
	if err != nil {
		return nil, err
	}

	return &rest.SavePreparedInlineMessageOK{ID: id}, nil
}
