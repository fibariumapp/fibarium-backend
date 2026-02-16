package matcher

import (
	"context"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	"go.uber.org/zap"
)

func (s *Service) CheckGuildMembers(ctx context.Context) error {
	items, err := s.repoChats.GetGuildList(ctx, domain.GetGuildListFilter{
		BotAdminID: domain.TelegramID(s.guildBotUser.ID),
		Status:     domain.GuildStatusActive,
	})
	if err != nil {
		return fmt.Errorf("CheckGuildMembers: failed get guild list: %w", err)
	}

	for i := range items {
		count, err := s.repoChats.GetGuildUsersCount(ctx, items[i].ChatID)
		if err != nil {
			s.logger.Info("CheckGuildMembers: failed repoChats.GetGuildUsersCount", zap.Any("guild", items[i]))
			continue
		}

		membersCount, err := s.botSvc.GetChatMemberCount(ctx, &bot.GetChatMemberCountParams{ChatID: int64(items[i].ChatID)})
		if err != nil {
			s.logger.Info("CheckGuildMembers: failed tgbotapi GetChatMembersCount", zap.Any("guild", items[i]))
			continue
		}

		if count == uint32(membersCount) {
			continue
		}

		s.logger.Info("CheckGuildMembers: bot members check started",
			zap.Any("name", items[i].Name),
			zap.Any("chatID", items[i].ChatID),
			zap.Any("db members count", count),
			zap.Any("bot api members count", membersCount),
		)

		members, err := s.repoChats.GetGuildMembers(ctx, items[i].ChatID, 1000)
		if err != nil {
			s.logger.Info("CheckGuildMembers: failed repoChats.GetGuildMembers", zap.Any("guild", items[i]))
			continue
		}

		var accessStatusGuilds []domain.GuildAccess
		for j := range members {
			req := bot.GetChatMemberParams{
				UserID: int64(members[j].TelegramID),
				ChatID: int64(items[i].ChatID),
			}

			member, err := s.botSvc.GetChatMember(ctx, &req)
			if err != nil {
				s.logger.Info("CheckGuildMembers: failed get bot chat member", zap.Any("name", items[i].Name), zap.Any("req", req))
				continue
			}

			if member.Member != nil || member.Administrator != nil || member.Owner != nil {
				continue
			}

			accessStatusGuilds = append(accessStatusGuilds, domain.GuildAccess{
				TelegramID: members[j].TelegramID,
				ChatID:     items[i].ChatID,
				Status:     domain.GuildAccessStatusReady,
			})
		}

		if len(accessStatusGuilds) > 0 {
			err = s.repoChats.BatchUpdateGuildAccessStatus(ctx, accessStatusGuilds...)
			if err != nil {
				s.logger.Info("CheckGuildMembers: failed update chat access status", zap.Any("name", items[i].Name), zap.Any("req", accessStatusGuilds))
				continue
			}

			s.logger.Info("CheckGuildMembers: successfully update chat access status", zap.Any("name", items[i].Name), zap.Int("count removed", len(accessStatusGuilds)))
		}
	}

	return nil
}

type GuildUpdateAccessRequest struct {
	UserStatus *domain.UserStatus // deactivated
	TelegramID domain.TelegramID
	UserID     domain.UserID
	ChatID     domain.ChatID
	Status     domain.GuildAccessStatus
}

func (s *Service) GuildUpdateAccess(ctx context.Context, req GuildUpdateAccessRequest) error {
	if req.UserStatus != nil && *req.UserStatus != domain.UserStatusActive {
		guilds, err := s.repoChats.GetUserGuilds(ctx, req.TelegramID, domain.GetUserGuildsFilter{
			Status: domain.GuildAccessStatusAccepted,
		})
		if err != nil {
			return err
		}

		if len(guilds) == 0 {
			return nil
		}

		var updateAccessStatus []domain.GuildAccess
		for i := range guilds {
			kickCfg := bot.BanChatMemberParams{
				ChatID:         int64(guilds[i].ChatID),
				UserID:         int64(req.TelegramID),
				RevokeMessages: true,
			}
			_, err = s.botSvc.BanChatMember(ctx, &kickCfg)
			if err != nil {
				return fmt.Errorf("GuildUpdateAccess: KickChatMemberConfig failed request %d: %w", req.TelegramID, err)
			}

			unbanCfg := bot.UnbanChatMemberParams{
				ChatID:       int64(guilds[i].ChatID),
				UserID:       int64(req.TelegramID),
				OnlyIfBanned: true,
			}
			_, err = s.botSvc.UnbanChatMember(ctx, &unbanCfg)
			if err != nil {
				return fmt.Errorf("GuildUpdateAccess: UnbanChatMemberConfig failed request %d: %w", req.TelegramID, err)
			}

			updateAccessStatus = append(updateAccessStatus, domain.GuildAccess{
				TelegramID: req.TelegramID,
				ChatID:     guilds[i].ChatID,
				Status:     domain.GuildAccessStatusReady,
			})
		}

		err = s.repoChats.BatchUpdateGuildAccessStatus(ctx, updateAccessStatus...)
		if err != nil {
			return err
		}
	}

	return nil
}
