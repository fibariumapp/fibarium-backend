package access

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
)

var ErrInvalidBotPermissionForChannel = errors.New("invalid bot permission for channel")

type BotHasAccessRequest struct {
	ChatID             domain.ChatID
	BotID              domain.TelegramID
	CanInviteUsers     bool
	CanRestrictMembers bool
}

func BotHasAccess(ctx context.Context, botSvc *bot.Bot, req BotHasAccessRequest) error {
	admins, err := botSvc.GetChatAdministrators(ctx, &bot.GetChatAdministratorsParams{ChatID: int64(req.ChatID)})
	if err != nil {
		return err
	}

	for i := range admins {
		if admins[i].Administrator == nil {
			continue
		}

		if admins[i].Administrator.User.ID != int64(req.BotID) {
			continue
		}

		if admins[i].Administrator.CanInviteUsers != req.CanInviteUsers {
			return fmt.Errorf("bot must have CanInviteUsers rules [chatID: %d botID: %d]", req.ChatID, req.BotID)
		}

		if admins[i].Administrator.CanRestrictMembers != req.CanRestrictMembers {
			return fmt.Errorf("bot must have CanRestrictMembers rules [chatID: %d botID: %d]", req.ChatID, req.BotID)
		}

		return nil
	}

	return ErrInvalidBotPermissionForChannel
}
