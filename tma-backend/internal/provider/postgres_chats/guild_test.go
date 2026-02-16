package postgres_chats_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/guilds"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
	"fibarium/go-kit/utils"
)

func createChatForUser(whitelistCount int) guilds.Guild {
	resp := guilds.Guild{
		Name:        uuid.NewString(),
		Description: utils.Ptr(uuid.NewString()),
		ShortInfo:   utils.Ptr(uuid.NewString()),
		ChatID:      domain.ChatID(rand.Int64()),
		Status:      domain.GuildStatusActive,
		UUID:        domain.GuildID(uuid.New()),
		LogoURL:     uuid.NewString(),
		Points:      100,
		BotAdminID:  domain.TelegramID(rand.Int64()),
		PropData:    jsoniter.RawMessage(`{"offchain":[{"points":10000,"position":1}],"socials":[{"link":"https://t.me/fibarium","group_name":"@fibarium","type":"telegram_group"}],"onchain":[{"balance":1000000000,"address":"EQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAM9c","chain_id":950000,"type":"token"}]}`),
	}

	for i := 0; i < whitelistCount; i++ {
		resp.Whitelist = append(resp.Whitelist, domain.TelegramID(rand.Int64()))
	}

	return resp
}

func (s *TestSuite) TestHasAccessInGuild() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful has access ready in guild", func() {
		chat := createChatForUser(1)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		hasAccess, err := s.repo.HasAccessInGuild(ctx, chat.Whitelist[0], chat.ChatID)
		s.NoError(err)
		s.True(hasAccess)
	})

	s.Run("successful forbidden in guild", func() {
		chat := createChatForUser(1)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		hasAccess, err := s.repo.HasAccessInGuild(ctx, domain.TelegramID(rand.Int64()), chat.ChatID)
		s.NoError(err)
		s.False(hasAccess)
	})
}

func (s *TestSuite) TestGetGuildUsersCount() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful users count > 0 in guild", func() {
		const whiteList = 5
		chat := createChatForUser(whiteList)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		for i := range chat.Whitelist {
			err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
				TelegramID: chat.Whitelist[i],
				ChatID:     chat.ChatID,
				Status:     domain.GuildAccessStatusAccepted,
			})
			s.NoError(err)
		}

		count, err := s.repo.GetGuildUsersCount(ctx, chat.ChatID)
		s.NoError(err)
		s.True(count > 0)
		s.True(count == whiteList)
	})

	s.Run("successful users count = 0 in guild", func() {
		count, err := s.repo.GetGuildUsersCount(ctx, domain.ChatID(rand.Int64()))
		s.NoError(err)
		s.True(count == 0)
	})
}

func (s *TestSuite) TestGetUsersFromGuild() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful get top users from guild", func() {
		const whiteList = 5
		chat := createChatForUser(whiteList)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		for i := range chat.Whitelist {
			_, err = s.pgPool.Exec(ctx,
				`update tg_private_chat_access set status = $1 where chat_id = $2 and telegram_id = $3`,
				domain.GuildAccessStatusAccepted, chat.ChatID, chat.Whitelist[i],
			)
			s.NoError(err)
		}

		ids, err := s.repo.GetUsersFromGuild(ctx, chat.ChatID, 10)
		s.NoError(err)
		s.True(len(ids) > 0)
		s.True(len(ids) == whiteList)
	})

	s.Run("failure get top users from guild", func() {
		ids, err := s.repo.GetUsersFromGuild(ctx, domain.ChatID(rand.Int64()), 10)
		s.NoError(err)
		s.Empty(ids)
	})
}

func (s *TestSuite) TestGetGuildListForUser() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("successful get guild list for user with FORBIDDEN status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		const chatCount = 10
		chatStore := make(map[domain.ChatID]guilds.Guild)
		for i := 0; i < chatCount; i++ {
			chat := createChatForUser(0)
			err = s.repo.CreateChatList(ctx, chat)
			s.NoError(err)
			chatStore[chat.ChatID] = chat
		}

		telegramID := domain.TelegramID(rand.Int())
		guilds, err := s.repo.GetGuildListForUser(ctx, telegramID)
		s.NoError(err)
		s.True(len(guilds) > 0)
		for i := range guilds {
			s.Equal(domain.GuildAccessStatusUnspecified, guilds[i].GuildAccessStatus)
			s.Equal(uint32(0), guilds[i].CountUsers)
			s.Equal(0, len(guilds[i].PhotoUsers))

			chat := chatStore[guilds[i].ChatID]
			s.Equal(chat.UUID, guilds[i].ID)
			s.Equal(chat.ChatID, guilds[i].ChatID)
			s.Equal(chat.Name, guilds[i].Name)
			s.Equal(chat.Description, guilds[i].Description)
			s.Equal(chat.ShortInfo, guilds[i].ShortInfo)
			s.Equal(chat.Points, guilds[i].Points)
			s.Equal(chat.LogoURL, *guilds[i].LogoURL)
			// s.Empty(guilds[i].Link)
		}
	})

	s.Run("successful get guild list for user with READY status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		const chatCount = 10
		telegramID := domain.TelegramID(rand.Int())
		chatStore := make(map[domain.ChatID]guilds.Guild)
		for i := 0; i < chatCount; i++ {
			chat := createChatForUser(0)
			err = s.repo.CreateChatList(ctx, chat)
			s.NoError(err)
			chatStore[chat.ChatID] = chat

			err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
				TelegramID: telegramID,
				ChatID:     chat.ChatID,
				Status:     domain.GuildAccessStatusReady,
			})
			s.NoError(err)
		}

		guilds, err := s.repo.GetGuildListForUser(ctx, telegramID)
		s.NoError(err)
		s.True(len(guilds) > 0)
		for i := range guilds {
			s.Equal(domain.GuildAccessStatusReady, guilds[i].GuildAccessStatus)
			s.Equal(uint32(0), guilds[i].CountUsers)
			s.Equal(0, len(guilds[i].PhotoUsers))

			chat := chatStore[guilds[i].ChatID]
			s.Equal(chat.UUID, guilds[i].ID)
			s.Equal(chat.ChatID, guilds[i].ChatID)
			s.Equal(chat.Name, guilds[i].Name)
			s.Equal(chat.Description, guilds[i].Description)
			s.Equal(chat.ShortInfo, guilds[i].ShortInfo)
			s.Equal(chat.LogoURL, *guilds[i].LogoURL)
			// s.Equal(chat.Link, guilds[i].Link)
		}
	})

	s.Run("successful get guild list for user with INSIDE status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		const chatCount = 10
		telegramID := domain.TelegramID(rand.Int())
		chatStore := make(map[domain.ChatID]guilds.Guild)
		for i := 0; i < chatCount; i++ {
			chat := createChatForUser(0)
			err = s.repo.CreateChatList(ctx, chat)
			s.NoError(err)
			chatStore[chat.ChatID] = chat

			err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
				TelegramID: telegramID,
				ChatID:     chat.ChatID,
				Status:     domain.GuildAccessStatusAccepted,
			})
			s.NoError(err)
		}

		guilds, err := s.repo.GetGuildListForUser(ctx, telegramID)
		s.NoError(err)
		s.True(len(guilds) > 0)
		for i := range guilds {
			s.Equal(domain.GuildAccessStatusAccepted, guilds[i].GuildAccessStatus)
			s.Equal(uint32(0), guilds[i].CountUsers)
			s.Equal(0, len(guilds[i].PhotoUsers))

			chat := chatStore[guilds[i].ChatID]
			s.Equal(chat.UUID, guilds[i].ID)
			s.Equal(chat.ChatID, guilds[i].ChatID)
			s.Equal(chat.Name, guilds[i].Name)
			s.Equal(chat.Description, guilds[i].Description)
			s.Equal(chat.ShortInfo, guilds[i].ShortInfo)
			s.Equal(chat.LogoURL, *guilds[i].LogoURL)
			// s.Equal(chat.Link, guilds[i].Link)
		}
	})

	s.Run("successful get guild list for user with KICKED status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		const chatCount = 10
		telegramID := domain.TelegramID(rand.Int())
		chatStore := make(map[domain.ChatID]guilds.Guild)
		for i := 0; i < chatCount; i++ {
			chat := createChatForUser(0)
			err = s.repo.CreateChatList(ctx, chat)
			s.NoError(err)
			chatStore[chat.ChatID] = chat

			err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
				TelegramID: telegramID,
				ChatID:     chat.ChatID,
				Status:     domain.GuildAccessStatusBanned,
			})
			s.NoError(err)
		}

		guilds, err := s.repo.GetGuildListForUser(ctx, telegramID)
		s.NoError(err)
		s.Empty(guilds)
	})
}

func (s *TestSuite) TestGetGuildByExternalID() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("successful get guild by externalID for user with FORBIDDEN status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		chat := createChatForUser(0)
		err = s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		guild, err := s.repo.GetGuildByExternalID(ctx, telegramID, chat.UUID)
		s.NoError(err)
		s.Equal(domain.GuildAccessStatusUnspecified, guild.GuildAccessStatus)
		s.Equal(uint32(0), guild.CountUsers)
		s.Equal(0, len(guild.PhotoUsers))
		s.Equal(chat.UUID, guild.ID)
		s.Equal(chat.ChatID, guild.ChatID)
		s.Equal(chat.Name, guild.Name)
		s.Equal(chat.Description, guild.Description)
		s.Equal(chat.ShortInfo, guild.ShortInfo)
		s.Equal(chat.Points, guild.Points)
		s.Equal(chat.LogoURL, *guild.LogoURL)
		// s.Empty(guild.Link)
	})

	s.Run("successful get guild by externalID with READY status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		chat := createChatForUser(0)
		err = s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		_, err = s.pgPool.Exec(ctx,
			`insert into tg_private_chat_access(telegram_id, chat_id, status) values ($1, $2, $3)`,
			telegramID, chat.ChatID, domain.GuildAccessStatusReady,
		)
		s.NoError(err)

		guild, err := s.repo.GetGuildByExternalID(ctx, telegramID, chat.UUID)
		s.NoError(err)
		s.Equal(domain.GuildAccessStatusReady, guild.GuildAccessStatus)
		s.Equal(uint32(0), guild.CountUsers)
		s.Equal(0, len(guild.PhotoUsers))
		s.Equal(chat.UUID, guild.ID)
		s.Equal(chat.ChatID, guild.ChatID)
		s.Equal(chat.Name, guild.Name)
		s.Equal(chat.Description, guild.Description)
		s.Equal(chat.ShortInfo, guild.ShortInfo)
		s.Equal(chat.LogoURL, *guild.LogoURL)
		// s.Equal(chat.Link, guild.Link)
	})

	s.Run("successful get guild by externalID with INSIDE status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		chat := createChatForUser(0)
		err = s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
			TelegramID: telegramID,
			ChatID:     chat.ChatID,
			Status:     domain.GuildAccessStatusAccepted,
		})
		s.NoError(err)

		guild, err := s.repo.GetGuildByExternalID(ctx, telegramID, chat.UUID)
		s.NoError(err)
		s.Equal(domain.GuildAccessStatusAccepted, guild.GuildAccessStatus)
		s.Equal(uint32(0), guild.CountUsers)
		s.Equal(0, len(guild.PhotoUsers))
		s.Equal(chat.UUID, guild.ID)
		s.Equal(chat.ChatID, guild.ChatID)
		s.Equal(chat.Name, guild.Name)
		s.Equal(chat.Description, guild.Description)
		s.Equal(chat.ShortInfo, guild.ShortInfo)
		s.Equal(chat.LogoURL, *guild.LogoURL)
		// s.Equal(chat.Link, guild.Link)
	})

	s.Run("successful get guild by externalID with KICKED status", func() {
		_, err := s.pgPool.Exec(ctx, `truncate tg_private_chats cascade`)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		chat := createChatForUser(0)
		err = s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
			TelegramID: telegramID,
			ChatID:     chat.ChatID,
			Status:     domain.GuildAccessStatusBanned,
		})
		s.NoError(err)

		_, err = s.repo.GetGuildByExternalID(ctx, telegramID, chat.UUID)
		s.Error(err)
		s.ErrorIs(err, domain.ErrEntityNotFound)
	})
}

func (s *TestSuite) TestBatchUpdateGuildAccessStatus() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("successful batch update guild access status", func() {
		var err error
		telegramID := domain.TelegramID(rand.Int())
		chat := createChatForUser(0)
		err = s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
			TelegramID: telegramID,
			ChatID:     chat.ChatID,
			Status:     domain.GuildAccessStatusReady,
		})
		s.NoError(err)

		err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
			TelegramID: telegramID,
			ChatID:     chat.ChatID,
			Status:     domain.GuildAccessStatusAccepted,
		})
		s.NoError(err)
	})
}

func (s *TestSuite) TestGetGuildByChatID() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful get guild with prop data by Chat ID", func() {
		chat := createChatForUser(1)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		item, err := s.repo.GetGuildByChatID(ctx, chat.ChatID)
		s.NoError(err)
		s.Equal(chat.ChatID, item.ChatID)

		s.Equal(chat.Name, item.Name)
		s.Equal(*chat.Description, item.Description)
		s.Equal(*chat.ShortInfo, item.ShortInfo)
		s.Equal(chat.Status, item.Status)
		s.Equal(chat.UUID, item.ExternalID)
		s.Equal(chat.LogoURL, item.LogoURL)
		s.Equal(chat.BotAdminID, item.BotAdminID)
		s.NotEmpty(item.PropData.Onchain)
		s.NotEmpty(item.PropData.Socials)
		s.NotEmpty(item.PropData.Offchain)
	})

	s.Run("successful get guild WITHOUT prop data by Chat ID", func() {
		chat := createChatForUser(1)
		chat.PropData = nil
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		item, err := s.repo.GetGuildByChatID(ctx, chat.ChatID)
		s.NoError(err)
		s.Equal(chat.ChatID, item.ChatID)

		s.Equal(chat.Name, item.Name)
		s.Equal(*chat.Description, item.Description)
		s.Equal(*chat.ShortInfo, item.ShortInfo)
		s.Equal(chat.Status, item.Status)
		s.Equal(chat.UUID, item.ExternalID)
		s.Equal(chat.LogoURL, item.LogoURL)
		s.Equal(chat.BotAdminID, item.BotAdminID)
		s.Empty(item.PropData.Onchain)
		s.Empty(item.PropData.Socials)
		s.Empty(item.PropData.Offchain)
	})

	s.Run("failure get guild with prop data by Chat ID", func() {
		_, err := s.repo.GetGuildByChatID(ctx, 0)
		s.Error(err)
		s.ErrorIs(err, domain.ErrEntityNotFound)
	})
}

func (s *TestSuite) TestUpdateGuild() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful update guild invite link", func() {
		chat := createChatForUser(1)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		req := domain.UpdateGuildRequest{
			InviteLink: uuid.NewString(),
			ChatID:     chat.ChatID,
		}
		err = s.repo.UpdateGuild(ctx, req)
		s.NoError(err)

		item, err := s.repo.GetGuildByChatID(ctx, chat.ChatID)
		s.NoError(err)
		s.Equal(chat.ChatID, item.ChatID)
		s.Equal(req.InviteLink, *item.InviteLink)
	})
}

func (s *TestSuite) TestHasRewardFromGuild() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("has reward from guild with true", func() {
		chat := createChatForUser(0)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		points := domain.Points(rand.IntN(100) + 1)
		err = s.repo.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
			TelegramID: telegramID,
			ChatID:     chat.ChatID,
			Status:     domain.GuildAccessStatusAccepted,

			Points: &points,
		})
		s.NoError(err)

		has, err := s.repo.HasRewardFromGuild(ctx, telegramID, chat.ChatID)
		s.NoError(err)
		s.True(has)
	})

	s.Run("has reward from guild with false", func() {
		chat := createChatForUser(0)
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		telegramID := domain.TelegramID(rand.Int())
		has, err := s.repo.HasRewardFromGuild(ctx, telegramID, chat.ChatID)
		s.NoError(err)
		s.False(has)
	})
}

func (s *TestSuite) TestGetGuildList() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful get guild list by moderator filter", func() {
		chat := createChatForUser(0)
		moderatorID := domain.TelegramID(rand.Int())
		chat.Moderators = []domain.TelegramID{moderatorID}
		err := s.repo.CreateChatList(ctx, chat)
		s.NoError(err)

		items, err := s.repo.GetGuildList(ctx, domain.GetGuildListFilter{ModeratorID: moderatorID})
		s.NoError(err)
		s.NotEmpty(items)
	})
}
