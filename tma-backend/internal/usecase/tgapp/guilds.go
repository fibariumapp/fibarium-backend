package tgapp

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	defaultUserGuildCount = 5
)

type GuildPreview struct {
	PhotoUsers []string
	CountUsers uint32
}

func (s *Service) GetGuildList(ctx context.Context, userID domain.UserID) ([]domain.GuildForUser, error) {
	user, err := s.userSvc.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	items, err := s.repoChats.GetGuildListForUser(ctx, user.TelegramID)
	if err != nil {
		return nil, err
	}

	for i := range items {
		if guildPreview, ok := s.guildPreviewCache.Get(items[i].ChatID); ok {
			items[i].CountUsers = guildPreview.CountUsers
			items[i].PhotoUsers = guildPreview.PhotoUsers
			continue
		}

		items[i].CountUsers, err = s.repoChats.GetGuildUsersCount(ctx, items[i].ChatID)
		if err != nil {
			s.logger.Info("error getting guild users count", zap.Error(err))
			continue
		}

		if items[i].CountUsers == 0 {
			continue
		}

		telegramIDs, err := s.repoChats.GetUsersFromGuild(ctx, items[i].ChatID, defaultUserGuildCount)
		if err != nil {
			s.logger.Info("error getting users from database", zap.Error(err))
			continue
		}

		if len(telegramIDs) == 0 {
			continue
		}

		items[i].PhotoUsers, err = s.repo.GetUserPreviewFromGuild(ctx, telegramIDs, defaultUserGuildCount)
		if err != nil {
			s.logger.Info("errors users preview from guild", zap.Error(err))
		}

		s.guildPreviewCache.Add(items[i].ChatID, GuildPreview{
			CountUsers: items[i].CountUsers,
			PhotoUsers: items[i].PhotoUsers,
		})
	}

	return items, nil
}

func (s *Service) GetGuildByExternalID(ctx context.Context, userID domain.UserID, externalID uuid.UUID) (domain.GuildForUser, error) {
	key := fmt.Sprintf("%d_%s", userID, externalID.String())
	if guild, ok := s.guildForUserCache.Get(key); ok {
		if uuid.UUID(guild.ID) != uuid.Nil && guild.ChatID != 0 {
			return guild, nil
		}
	}

	user, err := s.userSvc.GetUserByID(ctx, userID)
	if err != nil {
		return domain.GuildForUser{}, err
	}

	guild, err := s.repoChats.GetGuildByExternalID(ctx, user.TelegramID, domain.GuildID(externalID))
	if err != nil {
		s.guildForUserCache.Add(key, guild)
		return domain.GuildForUser{}, err
	}

	members, err := s.getGuildMembers(ctx, guild.ChatID)
	if err != nil {
		s.logger.Info("error getting guild member", zap.Error(err), zap.Int64("chatID", int64(guild.ChatID)))
	}
	guild.Members = members

	if len(members) > 0 {
		if guildPreview, ok := s.guildPreviewCache.Get(guild.ChatID); ok {
			guild.CountUsers = guildPreview.CountUsers
			s.guildForUserCache.Add(key, guild)
			return guild, nil
		}

		guild.CountUsers, err = s.repoChats.GetGuildUsersCount(ctx, guild.ChatID)
		if err != nil {
			s.logger.Info("error getting guild users count", zap.Error(err))
		}
	}

	s.guildForUserCache.Add(key, guild)

	return guild, nil
}

func (s *Service) getGuildMembers(ctx context.Context, chatID domain.ChatID) ([]domain.GuildMember, error) {
	items, err := s.repoChats.GetGuildMembers(ctx, chatID, 20)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, nil
	}

	for i := range items {
		user, err := s.userSvc.GetUserByTelegramID(ctx, items[i].TelegramID)
		if err != nil {
			if errors.Is(err, domain.ErrEntityNotFound) {
				continue
			}

			return nil, err
		}

		items[i].Points = user.TotalPoints
		items[i].Username = user.GetUsername()
		items[i].LogoURL = user.ProfileURL
	}

	return items, nil
}
