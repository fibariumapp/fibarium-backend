package rest

import (
	"context"
	"time"

	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"
	"tma-backend/pkg/utils"
)

func (h *Handler) TgGetGameSpinsForUser(ctx context.Context) (*rest.TgGetGameSpinsForUserOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	spins, err := h.us.TgApp.GetGameSpinsForUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return &rest.TgGetGameSpinsForUserOK{
		Spins:         uint32(spins.GameSpinsCount),
		NextUpdatedAt: utils.CalculateNextExecutionUnix(spins.JobUpdatedAt, time.Now()).Unix(),
	}, nil
}

func (h *Handler) TgGetGameSpinsList(ctx context.Context) (*rest.TgGetGameSpinsListOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	items, err := h.us.TgApp.GetGameSpinsList(ctx)
	if err != nil {
		return nil, err
	}

	resp := make([]rest.GameSpinItem, 0, len(items))
	for i := range items {
		resp = append(resp, rest.GameSpinItem{
			Title:  items[i].Title,
			ID:     items[i].ID,
			Points: uint32(items[i].Points),
		})
	}

	return &rest.TgGetGameSpinsListOK{Items: resp}, nil
}

func (h *Handler) TgGameSpinsCreateForUser(ctx context.Context) (*rest.TgGameSpinsCreateForUserOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	resp, err := h.us.TgApp.GameSpinsCreateForUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return &rest.TgGameSpinsCreateForUserOK{
		DelaySeconds: float64(resp.DelaySeconds),
		SpinsCount:   uint32(resp.SpinsCount),
		Points:       uint32(resp.Points),
		SpinID:       resp.SpinID,
	}, nil
}
