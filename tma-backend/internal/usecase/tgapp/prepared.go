package tgapp

import (
	"context"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

func (s *Service) SavePreparedInlineMessage(ctx context.Context, req domain.SavePreparedInlineMessageReq) (string, error) {
	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return "", fmt.Errorf("get user: %w", err)
	}

	var replyMarkup *models.InlineKeyboardMarkup
	if req.ButtonText != "" && req.ButtonURL != "" {
		replyMarkup = GetInlineKeyboardWebApp(req.ButtonText, req.ButtonURL)
	}

	res, err := s.botForStories.SavePreparedInlineMessage(context.TODO(), &bot.SavePreparedInlineMessageParams{
		UserID: int64(user.TelegramID),
		Result: &models.InlineQueryResultPhoto{
			ID:           uuid.NewString(),
			PhotoURL:     req.PhotoURL,
			ThumbnailURL: req.ThumbnailURL,
			Title:        req.Title,
			Caption:      req.Caption,
			ParseMode:    "HTML",
			ReplyMarkup:  replyMarkup,
		},
		AllowUserChats:    true,
		AllowBotChats:     true,
		AllowGroupChats:   true,
		AllowChannelChats: true,
	})
	if err != nil {
		return "", err
	}

	return res.ID, nil
}

func GetInlineKeyboardWebApp(text, url string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: text, URL: url},
			},
		},
	}
}
