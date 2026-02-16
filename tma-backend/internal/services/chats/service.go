package chats

import (
	"context"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
)

type Config struct {
	Token string `required:"true"`
}

type Service struct {
	botSvc *bot.Bot
}

func NewService(cfg Config) (*Service, error) {
	botSvc, err := bot.New(cfg.Token)
	if err != nil {
		return nil, err
	}

	return &Service{botSvc: botSvc}, nil
}

func (s *Service) IsChatMember(ctx context.Context, chatID domain.ChatID, telegramID domain.TelegramID) (bool, error) {
	req := bot.GetChatMemberParams{
		UserID: int64(telegramID),
	}

	if chatID != 0 {
		req.ChatID = int64(chatID)
	}

	member, err := s.botSvc.GetChatMember(ctx, &req)
	if err != nil {
		return false, err
	}

	if member.Member != nil || member.Administrator != nil || member.Owner != nil {
		return true, nil
	}

	return false, nil
}
