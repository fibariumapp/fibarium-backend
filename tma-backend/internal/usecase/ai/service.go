package ai

import (
	"context"
	"errors"
	"time"

	"tma-backend/internal/app/tgbot_chats/config"
	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	lru "github.com/hashicorp/golang-lru/v2"
	"fibarium/go-kit/log"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
)

var ErrInvalidModerator = errors.New("invalid moderator")
var json = jsoniter.ConfigCompatibleWithStandardLibrary

type repoChats interface {
	GetGuildByChatID(ctx context.Context, id domain.ChatID) (domain.Guild, error)
	CreatePoll(ctx context.Context, req domain.CreatePollRequest) error
}

type Service struct {
	repoChats  repoChats
	logger     *log.Logger
	botSvc     *bot.Bot
	guildCache *lru.Cache[domain.ChatID, domain.Guild]
	cfg        config.Config
}

func New(
	repoChats repoChats,
	cfg config.Config,
	logger *log.Logger,
) *Service {
	guildCache, err := lru.New[domain.ChatID, domain.Guild](100)
	if err != nil {
		logger.Fatal("ai: guild local cache new lru", zap.Error(err))
	}

	return &Service{
		repoChats:  repoChats,
		cfg:        cfg,
		guildCache: guildCache,
		logger:     logger,
	}
}

func (s *Service) CreatePoll(ctx context.Context, req domain.CreatePollRequest) error {
	guild, err := s.repoChats.GetGuildByChatID(ctx, req.ChatID)
	if err != nil {
		return err
	}

	var hasModerator bool
	for i := range guild.Moderators {
		if req.Creator == guild.Moderators[i] {
			hasModerator = true
			break
		}
	}

	if hasModerator == false {
		return ErrInvalidModerator
	}

	options := make([]models.InputPollOption, len(req.Options))
	for i := range req.Options {
		options[i] = models.InputPollOption{
			Text: req.Options[i],
		}
	}

	req.DeadlineAt = time.Now().Add(24 * time.Hour)
	requestCreatePoll := bot.SendPollParams{
		ChatID:          int64(req.ChatID),
		Question:        req.Question,
		Options:         options,
		Type:            "quiz",
		CorrectOptionID: req.CorrectOptionID,
		Explanation:     req.Explanation,
		CloseDate:       int(req.DeadlineAt.UTC().Unix()),
	}
	resp, err := s.botSvc.SendPoll(ctx, &requestCreatePoll)
	if err != nil {
		return err
	}

	req.ID = domain.PollID(resp.Poll.ID)
	req.Points = 150
	err = s.repoChats.CreatePoll(ctx, req)
	if err != nil {
		return err
	}

	return nil
}
