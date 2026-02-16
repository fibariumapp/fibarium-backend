package tgbot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tma-backend/internal/domain"
	"tma-backend/internal/usecase/payments"

	"fibarium/go-kit/utils"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.uber.org/zap"
)

func (s *Service) Handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message != nil && update.Message.From.IsBot {
		return
	}

	if update.PreCheckoutQuery != nil {
		req := domain.CheckPaymentStatusRequest{
			Payload:     utils.String2Bytes(update.PreCheckoutQuery.InvoicePayload),
			Currency:    update.PreCheckoutQuery.Currency,
			TotalAmount: float64(update.PreCheckoutQuery.TotalAmount),
		}
		if update.PreCheckoutQuery.From != nil {
			req.TelegramID = domain.TelegramID(update.PreCheckoutQuery.From.ID)
		}
		resp, err := s.paymentSvc.CheckPaymentStatus(ctx, req)
		if err != nil {
			s.logger.Error("check payment status", zap.Error(err), zap.Any("update", update))
			if errors.Is(err, domain.ErrEntityNotFound) {
				_, _ = b.AnswerPreCheckoutQuery(ctx, &bot.AnswerPreCheckoutQueryParams{
					PreCheckoutQueryID: update.PreCheckoutQuery.ID,
					ErrorMessage:       "Payment not found",
				})
				return
			}

			_, _ = b.AnswerPreCheckoutQuery(ctx, &bot.AnswerPreCheckoutQueryParams{
				PreCheckoutQueryID: update.PreCheckoutQuery.ID,
				ErrorMessage:       "Invalid payment or account status",
			})
			return
		}

		_, err = b.AnswerPreCheckoutQuery(ctx, &bot.AnswerPreCheckoutQueryParams{
			PreCheckoutQueryID: update.PreCheckoutQuery.ID,
			OK:                 resp.Status == domain.PaymentStatusPending && resp.ShopItemStatus == domain.ShopItemStatusActive,
		})
		if err != nil {
			s.logger.Error("answer pre checkout query", zap.Error(err), zap.Any("update", update))
			return
		}

		return
	}

	if update.Message != nil && update.Message.SuccessfulPayment != nil {
		payload, err := payments.GetPaymentPayload(utils.String2Bytes(update.PreCheckoutQuery.InvoicePayload))
		if err != nil {
			s.logger.Error("get payment payload", zap.Error(err), zap.Any("update", update))
			return
		}

		err = s.paymentSvc.CreatePaymentSuccessful(ctx, domain.CreatePaymentSuccessfulRequest{
			ID:                 payload.PaymentID,
			TelegramID:         domain.TelegramID(update.Message.From.ID),
			ExternalProviderID: update.Message.SuccessfulPayment.ProviderPaymentChargeID,
		})
		if err != nil {
			s.logger.Error("create payment successful", zap.Error(err), zap.Any("update", update))
			return
		}

		_, err = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      fmt.Sprintf("Payment was successful with payment payload: *%s*", update.Message.SuccessfulPayment.InvoicePayload),
			ParseMode: models.ParseModeMarkdown,
		})
		return
	}
}

func (s *Service) StartCommand(ctx context.Context, b *bot.Bot, update *models.Update) {
	var referralID string
	parts := strings.SplitN(update.Message.Text, " ", 2)
	if len(parts) > 1 {
		referralID = parts[1]
	}

	var err error
	_, err = s.getOrCreateUser(update.Message.From, referralID)
	if err != nil {
		s.logger.Info("StartCommand: create tg user", zap.Error(err), zap.Any("user", update.Message.From))
		return
	}

	text := `Welcome to Fibarium 🎮

First Web3 GameFI app with bind2earn mechanics 🕹️

Bind your TON wallet 💎
Make onchain transaction 🚀
Earn rewards 🎉

Launch app and start earn ⤵️`

	replyMarkup := models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text: "Launch",
					URL:  s.cfg.Bot.MiniAppURL,
				},
				{
					Text: "Join Community",
					URL:  "https://t.me/fibarium",
				},
			},
		},
	}

	_, err = b.SendPhoto(ctx, &bot.SendPhotoParams{
		ChatID:      update.Message.Chat.ID,
		Photo:       &models.InputFileString{Data: s.cfg.StaticFile.BaseURL + "/tgapp/background.jpg"},
		Caption:     text,
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: replyMarkup,
	})
	if err != nil {
		s.logger.Info("StartCommand: send message to user", zap.Error(err), zap.Any("user", update.Message.From))
	}
}
