package tgbot_chats

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/message"

	v1 "fibarium/go-kit/events/v1"
	v1Notification "fibarium/notification/pkg/api/notification/v1"

	"go.uber.org/zap"
)

func (s *Service) addUserPollAnswer(ctx context.Context, pollID domain.PollID, telegramID domain.TelegramID, index int64) error {
	poll, err := s.repoChats.GetPollByID(ctx, pollID)
	if err != nil {
		return fmt.Errorf("AddUserPollAnswer.GetPollByID: %w", err)
	}

	if poll.Status != domain.PollStatusActive {
		s.logger.Info("Polling completed", zap.String("pollID", string(pollID)))
		return nil
	}

	if time.Now().Compare(poll.DeadlineAt) > 0 {
		s.logger.Info("Polling deadline", zap.String("pollID", string(pollID)), zap.String("deadline", poll.DeadlineAt.String()))
		return nil
	}

	err = s.repoChats.BatchInsertPollUserAnswer(ctx, []domain.PollUserAnswer{
		{
			PollID:     pollID,
			TelegramID: telegramID,
			IsCorrect:  poll.CorrectOptionID == index,
		},
	}...)
	if err != nil {
		return fmt.Errorf("AddUserPollAnswer.BatchInsertPollUserAnswer: %w", err)
	}

	return nil
}

func (s *Service) SyncPollWithDeadline(ctx context.Context) error {
	items, err := s.repoChats.GetPollDeadlined(ctx)
	if err != nil {
		return fmt.Errorf("SyncPollWithDeadline.GetPollDeadlined: %w", err)
	}

	for i := range items {
		err = s.repoChats.UpdatePollStatus(ctx, items[i].PollID, domain.PollStatusCompleted)
		if err != nil {
			s.logger.Info("SyncPollWithDeadline.UpdatePollStatus", zap.Error(err), zap.String("pollID", string(items[i].PollID)))
			continue
		}

		winners, err := s.repoChats.GetPollWinners(ctx, items[i].PollID)
		if err != nil {
			s.logger.Info("SyncPollWithDeadline.GetPollWinners", zap.Error(err), zap.String("pollID", string(items[i].PollID)))
			continue
		}

		if len(winners.List) == 0 {
			continue
		}

		for _, telegramID := range winners.List {
			user, err := s.userSvc.GetUserByTelegramID(ctx, telegramID)
			if err != nil {
				s.logger.Info("SyncPollWithDeadline.GetUserByTelegramID", zap.Error(err), zap.Int64("telegramID", int64(telegramID)))
				continue
			}

			err = s.repo.UpdateUserPoints(ctx, domain.UpdateUserBalanceRequest{
				Balance:      items[i].Points,
				CurrencyType: domain.CurrencyTypePoints,
				UserID:       user.ID,
				ExternalType: 0,
				ExternalID:   0,
			})
			if err != nil {
				s.logger.Info("SyncPollWithDeadline.UpdateUserPoints", zap.Error(err), zap.Int64("telegramID", int64(telegramID)))
				continue
			}

			if user.ID > 0 && user.InvitedBy != nil {
				err = s.publisherSvc.ReferralsRewardCreateSend(ctx, &v1.RewardForReferral{
					Identifier:   &v1.RewardForReferral_TelegramID{TelegramID: int64(telegramID)},
					RewardType:   uint32(domain.RewardTypeGuildGame),
					Earned:       float64(items[i].Points),
					CurrencyType: uint32(domain.CurrencyTypePoints),
				})
				if err != nil {
					s.logger.Info("SyncPollWithDeadline: ReferralsRewardCreateSend publisherSvc", zap.Error(err))
					continue
				}
			}
		}

		msg := message.PollingCompleted()
		err = s.publisherSvc.NotificationPersonalMsgSend(ctx, &v1Notification.NotificationEvent{
			Text:      msg.TextEn,
			Service:   v1Notification.ExternalService_Telegram,
			Type:      v1Notification.MessageType_PersonalMessage,
			ParseMode: v1Notification.ParseMode_Markdown,
			TgPayload: &v1Notification.TgPayload{
				DisableNotification:   false,
				DisableWebPagePreview: true,
			},
			CreatedAt:  time.Now().UTC().Unix(),
			TelegramID: int64(items[i].ChatID),
		})
		if err != nil {
			s.logger.Info("SyncPollWithDeadline: NotificationPersonalMsgSend publisherSvc", zap.Error(err), zap.Int64("telegramID", int64(items[i].ChatID)))
			continue
		}
	}

	return nil
}
