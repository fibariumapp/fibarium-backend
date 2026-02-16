package tgbot_chats

import (
	"context"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (s *Service) createInviteLink(ctx context.Context, chatID domain.ChatID, botUser *models.User) (string, error) {
	name := fmt.Sprintf("invite link by %s (%d)", botUser.Username, botUser.ID)
	inviteLinkConfig := bot.CreateChatInviteLinkParams{
		ChatID:             int64(chatID),
		Name:               name,
		CreatesJoinRequest: true,
	}
	resp, err := s.botSvc.CreateChatInviteLink(ctx, &inviteLinkConfig)
	if err != nil {
		return "", err // Bad Request: not enough rights to manage chat invite link
	}

	return resp.InviteLink, nil
}
