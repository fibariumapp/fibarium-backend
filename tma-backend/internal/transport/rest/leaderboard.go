package rest

import (
	"context"

	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"
)

func (h *Handler) TgGetUserRankFromLeaderboard(ctx context.Context) (*rest.TgGetUserRankFromLeaderboardOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	rank, err := h.us.TgApp.GetTgUserRank(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return &rest.TgGetUserRankFromLeaderboardOK{
		Rank:        rank.Rank,
		TotalPoints: uint32(rank.TotalPoints),
	}, nil
}

func (h *Handler) TgGetLeaderboard(ctx context.Context) ([]rest.LeaderboardUser, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	items, err := h.us.TgApp.GetTgLeaderboard(ctx, 10) //nolint:mnd
	if err != nil {
		return nil, err
	}

	resp := make([]rest.LeaderboardUser, 0, len(items))
	for i := range items {
		resp = append(resp, rest.LeaderboardUser{
			Name:        items[i].Username,
			Rank:        uint32(i + 1), //nolint:gosec
			TotalPoints: uint32(items[i].TotalPoints),
		})
	}

	return resp, nil
}
