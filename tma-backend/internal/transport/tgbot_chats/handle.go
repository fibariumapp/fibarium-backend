package tgbot_chats

import (
	"context"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	v1Event "fibarium/go-kit/events/v1"

	"github.com/go-telegram/bot/models"
	"go.uber.org/zap"
)

func (s *Service) leftChatMemberHandler(ctx context.Context, msg *models.Message) error {
	fromChat := msg.Chat.ID
	telegramID := msg.LeftChatMember.ID

	s.logger.Info("Left Chat Member", zap.Int64("telegram_id", telegramID), zap.Int64("chat_id", fromChat))

	err := s.repoChats.BatchUpdateGuildAccessStatus(context.Background(),
		domain.GuildAccess{
			TelegramID: domain.TelegramID(telegramID),
			ChatID:     domain.ChatID(fromChat),
			Status:     domain.GuildAccessStatusReady,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to batchUpdatePrivateChatAccessStatus %v [telegramID: %d chatID: %d]", err, msg.LeftChatMember.ID, fromChat)
	}

	return nil
}

func (s *Service) chatJoinRequestHandler(ctx context.Context, req *models.ChatJoinRequest) error {
	chatID := req.Chat.ID
	userID := req.From.ID

	if s.chatIsWhitelisted(domain.ChatID(chatID)) == false {
		return nil
	}

	if s.getOrCreateRequestInFlight(domain.TelegramID(userID), domain.ChatID(chatID)) {
		return nil
	}

	err := s.publisherSvc.MatcherGuildAccessSend(context.Background(), &v1Event.MatcherGuildAccessStatus{
		Identifier:     &v1Event.MatcherGuildAccessStatus_TelegramID{TelegramID: userID},
		ChatID:         chatID,
		FromInviteLink: true,
	})
	if err != nil {
		return err
	}

	s.logger.Info("new request join has been sent in NATS", zap.Any("chat_id", chatID), zap.Any("telegram_id", userID))

	return nil
}

func (s *Service) newChatMemberHandler(ctx context.Context, msg *models.Message) error {
	_, err := s.botSvc.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    msg.Chat.ID,
		MessageID: msg.ID,
	})

	return err
}
