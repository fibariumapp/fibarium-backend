package matcher

import (
	"context"
	"fmt"

	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"

	"github.com/go-telegram/bot"
	v1Event "fibarium/go-kit/events/v1"

	"go.uber.org/zap"
)

const (
	errUserAlreadyParticipant = "Bad Request: USER_ALREADY_PARTICIPANT"
)

type guildInviteRequest struct {
	InvitedBy      *domain.UserID
	ErrorsList     []string
	ChatID         domain.ChatID
	TelegramID     domain.TelegramID
	UserID         domain.UserID
	GuildID        uint32
	BonusPoints    domain.Points
	BasePoints     domain.Points
	FromInviteLink bool
	HasAccess      bool
}

func (s *Service) guildInviteHandler(ctx context.Context, req guildInviteRequest) error {
	var err error

	if req.HasAccess {
		err = s.ApproveChatJoinRequest(ctx, req.ChatID, req.TelegramID)
	} else {
		err = s.DeclineChatJoinRequest(ctx, req.ChatID, req.TelegramID)
	}
	if err != nil {
		if err.Error() == errUserAlreadyParticipant {
			return nil
		}

		_ = utils.SendInternalErrorMessage(s.publisher, fmt.Sprintf("guildInviteHandler: handle request join %+v error: %v", req, err))
		return fmt.Errorf("failed handle user invite %w [chatID: %d telegramID: %d]", err, req.ChatID, req.TelegramID)
	}

	s.logger.Info("user access status", zap.Bool("hasAccess", req.HasAccess), zap.Int64("telegram_id", int64(req.TelegramID)), zap.Int64("chat_id", int64(req.ChatID)))

	guildAccess := domain.GuildAccess{
		TelegramID: req.TelegramID,
		ChatID:     req.ChatID,
	}

	if req.HasAccess {
		guildAccess.Status = domain.GuildAccessStatusAccepted
	}

	// check has accepted guilds?
	// check has achievements ?

	if req.HasAccess {
		countGuilds, _ := s.repoChats.GetUserGuildsCount(ctx, req.TelegramID)
		if countGuilds == 1 {
			err = s.publisher.RewardsAchievementsCreateSend(ctx, &v1Event.RewardAchievementCreateForUser{
				UserID:          uint64(req.UserID),
				AchievementType: uint32(domain.AchievementTypeFirstGuild),
			})
		} else if countGuilds == 10 {
			err = s.publisher.RewardsAchievementsCreateSend(ctx, &v1Event.RewardAchievementCreateForUser{
				UserID:          uint64(req.UserID),
				AchievementType: uint32(domain.AchievementTypeTenGuilds),
			})
		}
		if err != nil {
			s.logger.Info("failed to publish user achievement", zap.Error(err))
		}
	}

	if req.HasAccess && req.BonusPoints > 0 {
		// TODO: send to tgapp NATS consumer
		// TODO: add cache has reward from guild
		result, err := s.repoChats.HasRewardFromGuild(ctx, req.TelegramID, req.ChatID)
		if err != nil {
			return fmt.Errorf("failed get reward from guild reward %w", err)
		}

		if result == false { // add points for inviting in guild
			err = s.repo.UpdateUserPoints(ctx, domain.UpdateUserBalanceRequest{
				Balance:      req.BonusPoints,
				CurrencyType: domain.CurrencyTypePoints,
				UserID:       req.UserID,
				ExternalType: domain.UserBalanceHistoryTypeGuild,
				ExternalID:   uint64(req.GuildID),
			})
			if err != nil {
				return fmt.Errorf("failed update user points %w telegramID %d points %d", err, req.TelegramID, req.BonusPoints)
			}

			if req.UserID > 0 {
				_ = s.userSvc.UpdateUserCacheWithPointsByID(ctx, req.UserID, req.BonusPoints)
			}

			if req.InvitedBy != nil {
				err = s.publisher.ReferralsRewardCreateSend(ctx, &v1Event.RewardForReferral{
					Identifier:   &v1Event.RewardForReferral_UserID{UserID: int64(req.UserID)},
					RewardType:   uint32(domain.RewardTypeGuildAccess),
					Earned:       float64(req.BasePoints),
					CurrencyType: uint32(domain.CurrencyTypePoints),
				})
				if err != nil {
					s.logger.Error("guildInviteHandler ReferralsRewardCreateSend publisherSvc", zap.Error(err))
				}
			}

			guildAccess.Points = &req.BonusPoints
		}

		err = s.repoChats.BatchUpdateGuildAccessStatus(ctx, guildAccess)
		if err != nil {
			return fmt.Errorf("failed batch update guild access status 2 %w", err)
		}
	}

	return nil
}

func (s *Service) BanMemberFromChat(ctx context.Context, chatID domain.ChatID, userID domain.TelegramID) error {
	cfg := bot.BanChatMemberParams{
		ChatID:         int64(chatID),
		UserID:         int64(userID),
		RevokeMessages: true,
	}
	_, err := s.botSvc.BanChatMember(ctx, &cfg)
	if err != nil {
		return fmt.Errorf("KickMemberFromChat: failed to kick from chat member request: %w %+v", err, cfg)
	}

	return err
}

func (s *Service) UnbanMemberFromChat(ctx context.Context, chatID domain.ChatID, userID domain.TelegramID) error {
	cfg := bot.UnbanChatMemberParams{
		ChatID:       int64(chatID),
		UserID:       int64(userID),
		OnlyIfBanned: true,
	}
	_, err := s.botSvc.UnbanChatMember(ctx, &cfg)
	if err != nil {
		return fmt.Errorf("UnbanMemberFromChat: failed to unban from chat member request: %w %+v", err, cfg)
	}

	return err
}

func (s *Service) ApproveChatJoinRequest(ctx context.Context, chatID domain.ChatID, userID domain.TelegramID) error {
	cfg := bot.ApproveChatJoinRequestParams{
		ChatID: int64(chatID),
		UserID: int64(userID),
	}
	_, err := s.botSvc.ApproveChatJoinRequest(ctx, &cfg)
	if err != nil {
		return fmt.Errorf("ApproveChatJoinRequest: failed to approve chat join request: %w %+v", err, cfg)
	}

	return nil
}

func (s *Service) DeclineChatJoinRequest(ctx context.Context, chatID domain.ChatID, userID domain.TelegramID) error {
	cfg := bot.DeclineChatJoinRequestParams{
		ChatID: int64(chatID),
		UserID: int64(userID),
	}
	_, err := s.botSvc.DeclineChatJoinRequest(ctx, &cfg)
	if err != nil {
		return fmt.Errorf("DeclineChatJoinRequest: failed to decline chat join request: %w %+v", err, cfg)
	}

	return nil
}
