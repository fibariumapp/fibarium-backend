package tgbot_chats //nolint:revive,stylecheck

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"tma-backend/internal/app/tgbot_chats/config"
	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/guilds"
	"tma-backend/pkg/access"
	"tma-backend/pkg/utils"

	"fibarium/go-kit/constants"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"go.uber.org/zap"
)

type repo interface {
	UpdateUserPoints(ctx context.Context, req domain.UpdateUserBalanceRequest) error
}

type repoChats interface {
	HasAccessInGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID) (bool, error)
	BatchUpdateGuildAccessStatus(ctx context.Context, items ...domain.GuildAccess) error
	GetGuildList(ctx context.Context, filter domain.GetGuildListFilter) ([]domain.Guild, error)
	UpdateGuild(ctx context.Context, req domain.UpdateGuildRequest) error
	CreateChatList(ctx context.Context, items ...guilds.Guild) error

	GetPollByID(ctx context.Context, id domain.PollID) (domain.Poll, error)
	GetPollWinners(ctx context.Context, id domain.PollID) (domain.PollUserWinnerResult, error)
	BatchInsertPollUserAnswer(ctx context.Context, items ...domain.PollUserAnswer) error
	UpdatePollStatus(ctx context.Context, id domain.PollID, status domain.PollStatus) error
	GetPollDeadlined(ctx context.Context) ([]domain.PollShort, error)
}

type publisherSvc interface {
	MatcherGuildAccessSend(ctx context.Context, data *v1Event.MatcherGuildAccessStatus) error
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationPersonalMsgSend(_ context.Context, data *v1.NotificationEvent) error
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
}

type Service struct {
	repo            repo
	repoChats       repoChats
	userSvc         userSvc
	publisherSvc    publisherSvc
	logger          *log.Logger
	guildCache      *lru.Cache[domain.ChatID, domain.Guild]
	requestInFlight *expirable.LRU[string, struct{}]
	botSvc          *bot.Bot
	cfg             config.Config
	isStarted       bool
}

func New(
	repo repo,
	repoChats repoChats,
	userSvc userSvc,
	cfg config.Config,
	publisherSvc publisherSvc,
	logger *log.Logger,
) *Service {
	guildCache, err := lru.New[domain.ChatID, domain.Guild](100)
	if err != nil {
		logger.Fatal("guild local cache new lru", zap.Error(err))
	}

	var requestInFlightTTL time.Duration
	if cfg.Service.Environment == constants.ServiceEnvironmentLocal {
		requestInFlightTTL = time.Second
	} else if cfg.Service.Environment == constants.ServiceEnvironmentDev {
		requestInFlightTTL = 15 * time.Second
	} else if cfg.Service.Environment == constants.ServiceEnvironmentProd {
		requestInFlightTTL = time.Minute
	}

	return &Service{
		repo:            repo,
		repoChats:       repoChats,
		userSvc:         userSvc,
		cfg:             cfg,
		publisherSvc:    publisherSvc,
		logger:          logger,
		guildCache:      guildCache,
		requestInFlight: expirable.NewLRU[string, struct{}](10000, nil, requestInFlightTTL), //nolint:mnd
	}
}

func (s *Service) preloadGuilds(ctx context.Context) error {
	me, err := s.botSvc.GetMe(ctx)
	if err != nil {
		return err
	}
	s.logger.Info("current access bot with params", zap.Any("me", me))

	chats, err := guilds.GetAllGuilds(s.cfg.Service.Environment)
	if err != nil {
		return err
	}

	err = s.repoChats.CreateChatList(ctx, chats...)
	if err != nil {
		return err
	}
	s.logger.Info("preload guilds from json file successful completed")

	for _, chat := range chats {
		for _, telegramID := range chat.Blacklist {
			err = s.repoChats.BatchUpdateGuildAccessStatus(ctx, domain.GuildAccess{
				TelegramID: telegramID,
				ChatID:     chat.ChatID,
				Status:     domain.GuildAccessStatusBanned,
			})
			if err != nil {
				s.logger.Info("failed preload guild access status for blacklist", zap.Error(err))
			}
		}
	}

	items, err := s.repoChats.GetGuildList(ctx, domain.GetGuildListFilter{
		BotAdminID: domain.TelegramID(me.ID),
		Status:     domain.GuildStatusActive,
	})
	if err != nil {
		return err
	}

	s.logger.Info("current guild counts", zap.Int("items", len(items)))
	for i := range items {
		err = access.BotHasAccess(ctx, s.botSvc, access.BotHasAccessRequest{
			ChatID:             items[i].ChatID,
			BotID:              domain.TelegramID(me.ID),
			CanInviteUsers:     true,
			CanRestrictMembers: true,
		})
		if err != nil {
			_ = utils.SendInternalErrorMessage(s.publisherSvc, fmt.Sprintf("bot access to telegram channel restricted\nbot %s must have admin access to channel %s", me.Username, items[i].Name))

			s.logger.Info("failed to check bot has admin", zap.Error(err), zap.String("chat", items[i].Name), zap.String("bot", me.Username))
			continue
		}

		if items[i].InviteLink == nil {
			inviteLink, err := s.createInviteLink(ctx, items[i].ChatID, me)
			if err != nil {
				return fmt.Errorf("failed to create invite link: %w for guild: %s from bot (%v)", err, items[i].Name, me)
			}

			err = s.repoChats.UpdateGuild(ctx, domain.UpdateGuildRequest{
				InviteLink: inviteLink,
				ChatID:     items[i].ChatID,
			})
			if err != nil {
				return fmt.Errorf("failed to repo update invite link: %w (%s) for guild: %s from bot (%v)", err, inviteLink, items[i].Name, me)
			}

			items[i].InviteLink = &inviteLink
		}

		s.guildCache.Add(items[i].ChatID, items[i])

		s.logger.Info(
			"guild",
			zap.String("ID", uuid.UUID(items[i].ExternalID).String()),
			zap.String("name", items[i].Name),
			zap.Int64("botAdminID", int64(items[i].BotAdminID)),
			zap.Int64("chatID", int64(items[i].ChatID)),
			zap.String("inviteLink", *items[i].InviteLink),
		)
	}

	return nil
}

func (s *Service) createPolling(ctx context.Context) {
	s.logger.Info("start polling initialization")

	s.botSvc.Start(ctx)
}

func (s *Service) createWebhook(ctx context.Context) error {
	s.logger.Info("start webhook initialization", zap.String("address", s.cfg.ChatBot.Addr))

	var err error
	_, err = s.botSvc.SetWebhook(ctx, &bot.SetWebhookParams{
		URL:                s.cfg.ChatBot.WebhookURL,
		DropPendingUpdates: true,
		SecretToken:        uuid.NewString(),
	})
	if err != nil {
		return err
	}

	httpServer := http.Server{
		Addr:              s.cfg.ChatBot.Addr,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
		ReadHeaderTimeout: 3 * time.Second,
		Handler:           s.botSvc.WebhookHandler(),
	}

	go func() {
		err = httpServer.ListenAndServe()
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			s.logger.Fatal("failed to start http server", zap.Error(err))
		}
	}()

	s.botSvc.StartWebhook(ctx)

	return nil
}

func (s *Service) Start(ctx context.Context) error {
	if s.isStarted {
		return errors.New("already started")
	}

	opts := []bot.Option{
		bot.WithDefaultHandler(s.Handler),
		bot.WithMiddlewares(s.defaultMiddlewares()...),
	}

	if s.cfg.Service.Environment != constants.ServiceEnvironmentProd {
		opts = append(opts, bot.WithDebug())
	}

	var err error
	s.botSvc, err = bot.New(s.cfg.ChatBot.Token, opts...)
	if err != nil {
		return err
	}

	if err = s.preloadGuilds(ctx); err != nil {
		return err
	}

	if s.cfg.ChatBot.PollingMode {
		s.logger.Info("start bot polling mode")
		s.createPolling(ctx)
	} else {
		s.logger.Info("start bot webhook mode")
		err = s.createWebhook(ctx)
		if err != nil {
			return err
		}
	}

	s.isStarted = true

	return nil
}

func (s *Service) Handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message != nil && update.Message.From.IsBot {
		return
	}

	if update.PollAnswer != nil {
		s.logger.Info("poll answer", zap.Any("answer", update.PollAnswer))
		err := s.addUserPollAnswer(
			ctx,
			domain.PollID(update.PollAnswer.PollID),
			domain.TelegramID(update.PollAnswer.User.ID),
			int64(update.PollAnswer.OptionIDs[0]),
		)
		if err != nil {
			s.logger.Info("AddUserPollAnswer", zap.Error(err), zap.String("pollID", update.PollAnswer.PollID))
		}
	}

	if update.ChatJoinRequest != nil {
		err := s.chatJoinRequestHandler(ctx, update.ChatJoinRequest)
		if err != nil {
			s.logger.Info("chatJoinRequestHandler", zap.Error(err))
		}
	}

	if update.Message != nil && len(update.Message.NewChatMembers) > 0 {
		err := s.newChatMemberHandler(ctx, update.Message)
		if err != nil {
			s.logger.Info("newChatMemberHandler", zap.Error(err))
		}
	}

	if update.Message != nil && update.Message.LeftChatMember != nil {
		err := s.leftChatMemberHandler(ctx, update.Message)
		if err != nil {
			s.logger.Info("leftChatMemberHandler", zap.Error(err))
		}
	}
}

func (s *Service) chatIsWhitelisted(chatID domain.ChatID) bool {
	_, ok := s.guildCache.Get(chatID)
	if !ok {
		s.logger.Info("chat is unknown", zap.Int64("chatID", int64(chatID)))
	}
	return ok
}

func (s *Service) getOrCreateRequestInFlight(telegramID domain.TelegramID, chatID domain.ChatID) bool {
	key := fmt.Sprintf("%d:%d", telegramID, chatID)
	_, ok := s.requestInFlight.Get(key)
	if ok {
		s.logger.Info("join request already exist", zap.Any("telegramID", telegramID), zap.Any("chatID", chatID))
		return ok
	}

	s.requestInFlight.Add(key, struct{}{})

	return false
}

func (s *Service) Stop() {
	if s.isStarted && s.botSvc != nil {
		_, _ = s.botSvc.Close(context.Background())
		s.isStarted = false
	}
}
