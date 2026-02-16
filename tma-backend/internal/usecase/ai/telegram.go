package ai

import (
	"tma-backend/internal/domain"
)

type TelegramPoll struct {
	ID domain.PollID `json:"id"`
}

type CreatePollTelegramResponse struct {
	Poll TelegramPoll `json:"poll"`
}
