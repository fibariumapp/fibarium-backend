package rest

import (
	"context"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest-ai/v1"
)

func (h *Handler) CreatePoll(ctx context.Context, req *rest.CreatePollReq) error {
	err := h.us.AI.CreatePoll(ctx, domain.CreatePollRequest{
		Question:        req.Question,
		Explanation:     req.Explanation,
		Options:         req.Options,
		ChatID:          domain.ChatID(req.ChatID),
		CorrectOptionID: int(req.CorrectIndex),
		Creator:         domain.TelegramID(req.CreatorTelegramID),
	})
	if err != nil {
		return err
	}

	return nil
}
