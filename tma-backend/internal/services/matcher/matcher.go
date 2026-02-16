package matcher

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/access"
	"tma-backend/pkg/config"
	"tma-backend/pkg/message"
	"tma-backend/pkg/utils"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/network"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/tonkeeper/tonapi-go"
	"go.uber.org/zap"
)

type chatsCheckerSvc interface {
	IsChatMember(ctx context.Context, chatID domain.ChatID, telegramID domain.TelegramID) (bool, error)
}

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	RewardsAchievementsCreateSend(ctx context.Context, data *v1Event.RewardAchievementCreateForUser) error
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
}

type repoChats interface {
	HasAccessInGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID) (bool, error)
	GetGuildList(ctx context.Context, filter domain.GetGuildListFilter) ([]domain.Guild, error)
	GetGuildByChatID(ctx context.Context, id domain.ChatID) (domain.Guild, error)
	BatchUpdateGuildAccessStatus(ctx context.Context, items ...domain.GuildAccess) error
	HasRewardFromGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID) (bool, error)
	GetUserGuildsCount(ctx context.Context, telegramID domain.TelegramID) (uint32, error)
	GetGuildMembers(ctx context.Context, chatID domain.ChatID, limit int) ([]domain.GuildMember, error)
	GetGuildUsersCount(ctx context.Context, guildID domain.ChatID) (uint32, error)
	GetUserGuilds(ctx context.Context, telegramID domain.TelegramID, filter domain.GetUserGuildsFilter) ([]domain.GuildForUser, error)
}

type repo interface {
	UpdateUserPoints(ctx context.Context, req domain.UpdateUserBalanceRequest) error
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	GetCountReferrals(ctx context.Context, userID domain.UserID) uint32
	UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error
}

type tonCenterSvc interface {
	GetNftItemOwner(ctx context.Context, req domain.NFTItemDataRequest) ([]domain.NFTItemData, error)
	GetJettonWallet(ctx context.Context, owner, token string) (*domain.Jetton, error)
}

type Service struct {
	publisher             publisherSvc
	repo                  repo
	repoChats             repoChats
	chatsCheckerSvc       chatsCheckerSvc
	userSvc               userSvc
	tonCenterSvc          tonCenterSvc
	tonApiClient          *tonapi.Client
	logger                *log.Logger
	userAttemptCache      *expirable.LRU[domain.UserID, uint32]   // after 5 attempt ban 10 minute
	userTemporaryBanCache *expirable.LRU[domain.UserID, struct{}] // ban for spam
	guildCache            *expirable.LRU[domain.ChatID, domain.Guild]
	botSvc                *bot.Bot
	guildBotUser          *models.User
	guildBotCfg           config.Bot
	isInitialized         bool
}

func New(
	publisher publisherSvc,
	repo repo,
	repoChats repoChats,
	userSvc userSvc,
	chatsCheckerSvc chatsCheckerSvc,
	tonCenterSvc tonCenterSvc,
	tonApiClient *tonapi.Client,
	guildBotCfg config.Bot,
	logger *log.Logger,
) *Service {
	return &Service{
		publisher:             publisher,
		repo:                  repo,
		repoChats:             repoChats,
		userSvc:               userSvc,
		chatsCheckerSvc:       chatsCheckerSvc,
		logger:                logger,
		tonCenterSvc:          tonCenterSvc,
		tonApiClient:          tonApiClient,
		userAttemptCache:      expirable.NewLRU[domain.UserID, uint32](10000, nil, time.Minute),      //nolint:mnd
		userTemporaryBanCache: expirable.NewLRU[domain.UserID, struct{}](10000, nil, 10*time.Minute), //nolint:mnd
		guildCache:            expirable.NewLRU[domain.ChatID, domain.Guild](100, nil, 24*time.Hour), //nolint:mnd
		guildBotCfg:           guildBotCfg,
	}
}

func (s *Service) Start(ctx context.Context) error {
	var err error

	s.botSvc, err = bot.New(s.guildBotCfg.Token)
	if err != nil {
		return fmt.Errorf("matcher: bot.New: %w", err)
	}

	s.guildBotUser, err = s.botSvc.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("matcher: bot.GetMe: %w", err)
	}

	items, err := s.repoChats.GetGuildList(ctx, domain.GetGuildListFilter{
		BotAdminID: domain.TelegramID(s.guildBotUser.ID),
		Status:     domain.GuildStatusActive,
	})
	if err != nil {
		return fmt.Errorf("matcher: repoChats.GetGuildList: %w", err)
	}

	for i := range items {
		err = access.BotHasAccess(ctx, s.botSvc, access.BotHasAccessRequest{
			ChatID:             items[i].ChatID,
			BotID:              domain.TelegramID(s.guildBotUser.ID),
			CanInviteUsers:     true,
			CanRestrictMembers: true,
		})
		if err != nil {
			return fmt.Errorf("matcher: access.BotHasAccess: %w ChatID = %d Name = %s", err, items[i].ChatID, items[i].Name)
		}

		s.guildCache.Add(items[i].ChatID, items[i])
	}

	s.logger.Info("matcher: successfully initialized", zap.Int("count", len(items)))

	return nil
}

func (s *Service) HasAccessInGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID, fromInviteLink bool) (bool, error) {
	guild, err := s.getGuildByChatID(ctx, chatID)
	if err != nil {
		return false, fmt.Errorf("matcher: s.getGuildByChatID: %w", err)
	}

	user, err := s.userSvc.GetUserByTelegramID(ctx, telegramID)
	if err != nil {
		return false, err
	}

	points := guild.Points
	if user.UserPrivilege != nil && user.UserPrivilege.PointerBoost > 0 {
		points += domain.Points(utils.GetValueFromPercentage(uint32(points), user.UserPrivilege.PointerBoost))
	}

	guildInviteReq := guildInviteRequest{
		ChatID:         chatID,
		TelegramID:     user.TelegramID,
		UserID:         user.ID,
		BonusPoints:    points,
		BasePoints:     guild.Points,
		FromInviteLink: fromInviteLink,
		GuildID:        guild.ID,
		InvitedBy:      user.InvitedBy,
	}
	if slices.Contains(guild.Whitelist, user.TelegramID) {
		guildInviteReq.HasAccess = true
		err = s.handleAccessInGuild(ctx, guild, guildInviteReq)
		return err != nil, err
	}

	// TODO: add cache has reward from guild
	hasAccess, err := s.repoChats.HasAccessInGuild(ctx, telegramID, chatID)
	if err != nil {
		return false, fmt.Errorf("matcher: repoChats.HasAccessInGuild: %w", err)
	}

	if hasAccess {
		guildInviteReq.HasAccess = true
		err = s.handleAccessInGuild(ctx, guild, guildInviteReq)
		return err != nil, err
	}

	var errorsList []string
	for i := range guild.PropData.Offchain {
		if guild.PropData.Offchain[i].Points > 0 && user.BalancePoints < guild.PropData.Offchain[i].Points {
			errorsList = append(errorsList, fmt.Sprintf("❌Have %d points", guild.PropData.Offchain[i].Points))
		}

		s.logger.Info("guild.PropData.Offchain[i]", zap.Any("data", guild.PropData.Offchain[i]))

		if guild.PropData.Offchain[i].Referrals > 0 && s.userSvc.GetCountReferrals(ctx, user.ID) < guild.PropData.Offchain[i].Referrals {
			s.logger.Info("GetCountReferrals", zap.Any("GetCountReferrals", s.userSvc.GetCountReferrals(ctx, user.ID)))
			errorsList = append(errorsList, fmt.Sprintf("❌Have %d referrals", guild.PropData.Offchain[i].Referrals))
		}
	}

	for i := range guild.PropData.Socials {
		if guild.PropData.Socials[i].SocialType == domain.SocialTypeTelegram {
			isMember, err := s.chatsCheckerSvc.IsChatMember(
				ctx,
				guild.PropData.Socials[i].ChatID,
				user.TelegramID,
			)
			if err != nil {
				return false, fmt.Errorf("matcher: s.chatsCheckerSvc.IsChatMember: %w chatID: %d user: %d", err, guild.PropData.Socials[i].ChatID, user.TelegramID)
			}

			if !isMember {
				errorsList = append(errorsList, fmt.Sprintf("❌Subscribe [telegram channel](%s)", guild.PropData.Socials[i].Link))
			}
		}
	}

	for i := range guild.PropData.Onchain {
		if guild.PropData.Onchain[i].ChainID == network.TonMainnet && user.TonWallet == nil {
			errorsList = append(errorsList, "❌Bind TON wallet")
		}

		if guild.PropData.Onchain[i].IsValid() == false {
			continue
		}

		if guild.PropData.Onchain[i].OnchainType == domain.OnchainTypeNFT {
			items, err := s.tonCenterSvc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
				MinterAddress: guild.PropData.Onchain[i].Address,
				OwnerAddress:  *user.TonWallet,
			})
			if err != nil {
				_ = utils.SendInternalErrorMessage(s.publisher, fmt.Sprintf("tonCenterSvc.GetNftItems error %s %s %s", err.Error(), *user.TonWallet, guild.PropData.Onchain[i].Address))

				return false, err
			}

			if len(items) == 0 {
				errorsList = append(errorsList, fmt.Sprintf("❌Must have NFT item from [%s collection](%s)", guild.PropData.Onchain[i].Name, tonViewerLink(guild.PropData.Onchain[i].Address)))
			}
		} else if guild.PropData.Onchain[i].OnchainType == domain.OnchainTypeToken {
			if guild.PropData.Onchain[i].Address == "TON" {
				account, err := s.tonApiClient.GetAccount(ctx, tonapi.GetAccountParams{AccountID: *user.TonWallet})
				if err != nil {
					_ = utils.SendInternalErrorMessage(s.publisher, fmt.Sprintf("tonApiClient.GetAccount error %s %s", err.Error(), *user.TonWallet))

					return false, err
				}

				if guild.PropData.Onchain[i].Balance > uint64(account.Balance) {
					errorsList = append(errorsList, fmt.Sprintf("❌TON Balance >= %d", guild.PropData.Onchain[i].Balance))
				}
			} else {
				jetton, err := s.tonCenterSvc.GetJettonWallet(ctx, *user.TonWallet, guild.PropData.Onchain[i].Address)
				if err != nil {
					_ = utils.SendInternalErrorMessage(s.publisher, fmt.Sprintf("tonCenterSvc.GetJettonWallet error %s %s %s", err.Error(), *user.TonWallet, guild.PropData.Onchain[i].Address))

					return false, err
				}

				if jetton == nil || guild.PropData.Onchain[i].Balance > jetton.Balance {
					errorsList = append(errorsList, fmt.Sprintf("❌%s Balance >= %d", guild.PropData.Onchain[i].Name, guild.PropData.Onchain[i].Balance))
				}
			}

			return false, nil
		}
	}

	guildInviteReq.HasAccess = len(errorsList) == 0
	guildInviteReq.ErrorsList = errorsList
	err = s.handleAccessInGuild(ctx, guild, guildInviteReq)
	if err != nil {
		return false, err
	}

	return false, nil
}

func (s *Service) handleAccessInGuild(ctx context.Context, guild domain.Guild, req guildInviteRequest) error {
	err := s.guildInviteHandler(ctx, req)
	if err != nil {
		_ = utils.SendInternalErrorMessage(s.publisher, fmt.Sprintf("matcher.guildInviteHandler: error %s TelegramID=%d GuildName=%s", err.Error(), req.TelegramID, guild.Name))
		return err
	}

	if req.HasAccess {
		msg := message.AcceptedAccessGuild(guild.Name)
		err = s.publisher.NotificationPersonalMsgSend(ctx, &v1.NotificationEvent{
			Text:      msg.TextEn,
			Service:   v1.ExternalService_Telegram,
			Type:      v1.MessageType_PersonalMessage,
			ParseMode: v1.ParseMode_Markdown,
			TgPayload: &v1.TgPayload{
				DisableNotification:   false,
				DisableWebPagePreview: true,
			},
			CreatedAt:  time.Now().UTC().Unix(),
			TelegramID: int64(req.TelegramID),
			Buttons: []*v1.TelegramButton{
				{
					Text: "Open Guild",
					Link: *guild.InviteLink,
				},
			},
		})
	} else {
		msg := message.ForbiddenAccessGuild(guild.Name, strings.Join(req.ErrorsList, "\n"))
		err = s.publisher.NotificationPersonalMsgSend(ctx, &v1.NotificationEvent{
			Text:      msg.TextEn,
			Service:   v1.ExternalService_Telegram,
			Type:      v1.MessageType_PersonalMessage,
			ParseMode: v1.ParseMode_Markdown,
			TgPayload: &v1.TgPayload{
				DisableNotification:   false,
				DisableWebPagePreview: true,
			},
			CreatedAt:  time.Now().UTC().Unix(),
			TelegramID: int64(req.TelegramID),
		})
	}
	if err != nil {
		s.logger.Error("matcher: s.publisher.NotificationPersonalMsgSend", zap.Error(err))
	}

	return nil
}

func (s *Service) getGuildByChatID(ctx context.Context, chatID domain.ChatID) (domain.Guild, error) {
	item, ok := s.guildCache.Get(chatID)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repoChats.GetGuildByChatID(ctx, chatID)
	if err != nil {
		return item, err
	}

	if item.ChatID != 0 {
		if item.Status == domain.GuildStatusActive {
			s.guildCache.Add(item.ChatID, item)
			return item, nil
		}

		return item, domain.ErrGuildStatusDisabled
	}

	return item, domain.ErrEntityNotFound
}

func tonViewerLink(addr string) string {
	return "https://tonviewer.com/" + addr
}
