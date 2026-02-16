package tgapp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"tma-backend/internal/app/tgapp/config"
	"tma-backend/internal/domain"
	"tma-backend/internal/services/anton"
	boosterSvc "tma-backend/internal/services/booster"
	"tma-backend/internal/services/indexer"
	"tma-backend/internal/services/preload/achievements"
	"tma-backend/internal/services/preload/boosters"
	"tma-backend/internal/services/preload/contracts"
	"tma-backend/internal/services/preload/currencies"
	"tma-backend/internal/services/preload/game_spins"
	"tma-backend/internal/services/preload/nft_collections"
	"tma-backend/internal/services/preload/shops"
	"tma-backend/internal/services/preload/tasks"
	"tma-backend/pkg/cache"
	"tma-backend/pkg/utils"

	"github.com/dgraph-io/ristretto"
	"github.com/go-telegram/bot"
	"github.com/hashicorp/golang-lru/v2/expirable"
	jsoniter "github.com/json-iterator/go"
	"github.com/tonkeeper/tonapi-go"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/network"
	"fibarium/go-kit/pkg/shutdown"
	utilsKit "fibarium/go-kit/utils"
	"go.uber.org/zap"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

type repo interface {
	CreateTelegramUser(ctx context.Context, req domain.CreateTelegramUserRequest) (domain.UserID, error)
	GetTelegramUserByID(ctx context.Context, tgUserID domain.UserID) (domain.TelegramUser, error)
	GetTgUserRank(ctx context.Context, id domain.UserID) (domain.UserRank, error)
	GetTgLeaderboard(ctx context.Context, count int) ([]domain.LeaderboardUser, error)
	UpdateUserInfo(ctx context.Context, req domain.UpdateUserInfoRequest) error

	GetAchievementUnclaimedList(ctx context.Context, userID domain.UserID, count int) ([]domain.Achievement, error)
	UpdateAchievementClaimed(ctx context.Context, userID domain.UserID, achID domain.AchievementID, points domain.Points) error
	CheckUserAchievementStatus(ctx context.Context, userID domain.UserID, achID domain.AchievementID) (domain.UserAchievementStatus, error)

	GetTelegramUserGameSpins(ctx context.Context, tgUserID domain.UserID) (domain.GameSpinInfo, error)
	GameSpinsUpdateForUser(ctx context.Context, tgUserID domain.UserID, items ...GameSpinUserUpdate) (domain.GameSpinsUpdateResponse, error)
	GameSpinsCreateForUser(ctx context.Context, userID domain.UserID, userSpinsCount domain.GameSpinsCount, item domain.GameSpinItem) (domain.GameSpinsCount, error)
	GetGameSpinsList(ctx context.Context) ([]domain.GameSpinItem, error)
	GetActivitiesForUser(ctx context.Context, taskCategory domain.TaskCategory, tgUserID domain.UserID) ([]domain.Task, error)
	GetPropertyByID(ctx context.Context, propertyID uint32) (*domain.Task, error)

	CreateUserProperty(ctx context.Context, req domain.CreateRepoUserPropertyReq) error
	GetUserPropertyByFilterWallet(ctx context.Context, req domain.WalletProperty) (domain.UserTask, error)
	GetUserPropertyByFilterWeb(ctx context.Context, req domain.WebProperty) (domain.UserTask, error)
	GetUserTaskState(ctx context.Context, taskID uint32, userID domain.UserID) (domain.UserTaskState, error)
	GetUserPropertyByFilterReferralClaim(ctx context.Context, req domain.ReferralClaimProperty) (domain.UserTask, error)
	UpdateUserGameSpins(ctx context.Context, currentTime time.Time) error

	CreateTaskList(ctx context.Context, items ...tasks.Task) error
	CreateGameSpinList(ctx context.Context, items ...game_spins.GameSpin) error
	CreateGodClean(ctx context.Context, userID domain.UserID) error

	GetUserPreviewFromGuild(ctx context.Context, ids []domain.TelegramID, count uint32) ([]string, error)

	CreateAchievementList(ctx context.Context, items ...achievements.Achievement) error
	GetAchievementListForUser(ctx context.Context, userID domain.UserID, count int) ([]domain.Achievement, error)

	CreateCurrencies(ctx context.Context, items ...currencies.Currency) error
	CreateShopItemList(ctx context.Context, items ...shops.ShopItem) error
	CreateBoosters(ctx context.Context, items ...boosters.Booster) error
	CreateNftCollection(ctx context.Context, items ...nft_collections.Contract) error

	CreateTablesMapping(ctx context.Context) error

	GetFibariumFrens(ctx context.Context, req domain.GetFibariumFrensRequest) (domain.FibariumFrensNftItem, error)
	GetUserBoosters(ctx context.Context, req domain.GetUserBoostersRequest) ([]domain.UserBooster, error)
	GetBoosterByID(ctx context.Context, id domain.BoosterID) (domain.Booster, error)
}

type repoChats interface {
	GetGuildListForUser(ctx context.Context, telegramID domain.TelegramID) ([]domain.GuildForUser, error)
	GetGuildUsersCount(ctx context.Context, guildID domain.ChatID) (uint32, error)
	GetUsersFromGuild(ctx context.Context, guildID domain.ChatID, count uint32) ([]domain.TelegramID, error)
	GetGuildByExternalID(ctx context.Context, telegramID domain.TelegramID, externalID domain.GuildID) (domain.GuildForUser, error)
	GetGuildMembers(ctx context.Context, chatID domain.ChatID, limit int) ([]domain.GuildMember, error)
}

type repoIndexer interface {
	CreateTonWallet(ctx context.Context, req domain.CreateTonWalletRequest) error
	GetUserTonWallet(ctx context.Context, userID domain.UserID) (string, error)
	CreateContracts(ctx context.Context, items ...contracts.Contract) error
	GetWallets(ctx context.Context) ([]string, error)
}

type repoRedis interface {
	StoreTelegramUser(
		ctx context.Context,
		telegramID int64,
		internalUserID domain.UserID,
		ttl time.Duration,
	) error
	GetTelegramUser(ctx context.Context, telegramID int64) (domain.UserID, error)
	UpdateUserCountAction(ctx context.Context, userID domain.UserID, action string) (uint32, error)
	UpdateUserCountActionWithCount(ctx context.Context, userID domain.UserID, action string, count int64) (uint32, error)
	GetUserCountAction(ctx context.Context, userID domain.UserID, action string) (uint32, error)
}

type userSvc interface {
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error
	UpdateUserCacheWithTonWallet(ctx context.Context, id domain.UserID, wallet string) error
	GetCountReferrals(ctx context.Context, userID domain.UserID) uint32
}

type tonCenterSvc interface {
	GetNftItemOwner(ctx context.Context, req domain.NFTItemDataRequest) ([]domain.NFTItemData, error)
}

type rewardSvc interface {
	GetUserAchievementStatus(ctx context.Context, userID domain.UserID, achType domain.AchievementType) (bool, error)
	GetAchievementByType(ctx context.Context, achType domain.AchievementType) (domain.Achievement, error)
}

type chatsCheckerSvc interface {
	IsChatMember(ctx context.Context, chatID domain.ChatID, telegramID domain.TelegramID) (bool, error)
}

type publisherSvc interface {
	RewardsAchievementsCreateSend(ctx context.Context, data *v1Event.RewardAchievementCreateForUser) error
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
	MatcherUpdateAccessSend(_ context.Context, data *v1Event.MatcherUpdateAccessStatus) error
}

type Service struct {
	shutdown                 shutdown.Shutdown
	repo                     repo
	repoChats                repoChats
	repoIndexer              repoIndexer
	repoRedis                repoRedis
	publisherSvc             publisherSvc
	tonCenterSvc             tonCenterSvc
	antonSvc                 *anton.Service
	boosterSvc               *boosterSvc.Service
	chatsCheckerSvc          chatsCheckerSvc
	userSvc                  userSvc
	rewardSvc                rewardSvc
	cfg                      *config.Config
	tonApiClient             *tonapi.Client
	logger                   *log.Logger
	cache                    *ristretto.Cache
	propertyCache            *expirable.LRU[uint32, *domain.Task]
	guildPreviewCache        *expirable.LRU[domain.ChatID, GuildPreview]
	guildForUserCache        *expirable.LRU[string, domain.GuildForUser]
	chGameSpinsCreateForUser chan gameSpinsCreateForUserResult
	botForStories            *bot.Bot
	indexerSvc               *indexer.Service
	spinList                 domain.GameSpinList
}

func New(
	ctx context.Context,
	botForStories *bot.Bot,
	cfg *config.Config,
	cache *ristretto.Cache,
	repo repo,
	repoChats repoChats,
	repoIndexer repoIndexer,
	repoRedis repoRedis,
	publisherSvc publisherSvc,
	userSvc userSvc,
	rewardSvc rewardSvc,
	tonCenterSvc tonCenterSvc,
	tonApiClient *tonapi.Client,
	chatsCheckerSvc chatsCheckerSvc,
	indexerSvc *indexer.Service,
	boosterSvc *boosterSvc.Service,
	logger *log.Logger,
) *Service {
	return &Service{
		shutdown:                 shutdown.New(ctx),
		botForStories:            botForStories,
		cache:                    cache,
		cfg:                      cfg,
		repo:                     repo,
		repoChats:                repoChats,
		repoIndexer:              repoIndexer,
		repoRedis:                repoRedis,
		tonCenterSvc:             tonCenterSvc,
		tonApiClient:             tonApiClient,
		chatsCheckerSvc:          chatsCheckerSvc,
		publisherSvc:             publisherSvc,
		rewardSvc:                rewardSvc,
		logger:                   logger,
		userSvc:                  userSvc,
		indexerSvc:               indexerSvc,
		propertyCache:            expirable.NewLRU[uint32, *domain.Task](100, nil, time.Hour),              //nolint:mnd
		guildPreviewCache:        expirable.NewLRU[domain.ChatID, GuildPreview](100, nil, time.Hour),       //nolint:mnd
		guildForUserCache:        expirable.NewLRU[string, domain.GuildForUser](10000, nil, 5*time.Minute), //nolint:mnd
		chGameSpinsCreateForUser: make(chan gameSpinsCreateForUserResult, 100),
		antonSvc:                 anton.NewService(anton.Config{URL: "X"}, logger),
		boosterSvc:               boosterSvc,
	}
}

func (s *Service) Run(ctx context.Context) error {
	err := s.preloadItemsForTMA(ctx)
	if err != nil {
		return err
	}

	err = s.repo.CreateTablesMapping(ctx)
	if err != nil {
		return err
	}

	s.spinList, err = s.repo.GetGameSpinsList(ctx)
	if err != nil {
		return err
	}

	if len(s.spinList) == 0 {
		return fmt.Errorf("no game spins found")
	}

	go s.workerGameSpinsCreateForUser()

	return nil
}

func (s *Service) getPropertyID(ctx context.Context, id uint32) (*domain.Task, error) {
	item, ok := s.propertyCache.Get(id)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repo.GetPropertyByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if item.ID > 0 {
		if item.IsActive {
			s.propertyCache.Add(id, item)
			return item, nil
		}

		return nil, domain.ErrPropertyTypeDisabled
	}

	return nil, domain.ErrEntityNotFound
}

func (s *Service) GetTelegramUser(ctx context.Context, userID domain.UserID) (domain.TelegramUser, error) {
	spins, err := s.repo.GetTelegramUserGameSpins(ctx, userID)
	if err != nil {
		return domain.TelegramUser{}, err
	}

	achList, err := s.repo.GetAchievementUnclaimedList(ctx, userID, 3)
	if err != nil {
		return domain.TelegramUser{}, err
	}

	user, err := s.userSvc.GetUserByID(ctx, userID)
	if err != nil {
		return domain.TelegramUser{}, err
	}
	user.GameSpinsCount = spins.GameSpinsCount
	user.UnclaimedAchievements = achList

	return user, nil
}

func (s *Service) GetGameSpinsForUser(ctx context.Context, tgUserID domain.UserID) (domain.GameSpinInfo, error) {
	return s.repo.GetTelegramUserGameSpins(ctx, tgUserID)
}

func (s *Service) GetTgUserRank(ctx context.Context, id domain.UserID) (domain.UserRank, error) {
	return s.repo.GetTgUserRank(ctx, id)
}

func (s *Service) GetTgLeaderboard(ctx context.Context, count int) ([]domain.LeaderboardUser, error) {
	key := cache.UserLeaderboardTMA()
	if data, ok := s.cache.Get(key); ok {
		return data.([]domain.LeaderboardUser), nil
	}

	items, err := s.repo.GetTgLeaderboard(ctx, count)
	if err != nil {
		return nil, err
	}

	s.cache.SetWithTTL(key, items, 0, cache.UserLeaderboardTelegramTTL)
	s.cache.Wait()

	return items, nil
}

func (s *Service) UpdateUserProfile(ctx context.Context, req domain.UpdateUserInfoRequest) error {
	err := s.repo.UpdateUserInfo(ctx, req)
	if err != nil {
		return err
	}

	if req.UserStatus > 0 {
		request := new(v1Event.MatcherUpdateAccessStatus) // TODO: sync pool
		if req.UserID > 0 {
			request.Identifier = &v1Event.MatcherUpdateAccessStatus_UserID{UserID: int64(req.UserID)}
		} else if req.TelegramID > 0 {
			request.Identifier = &v1Event.MatcherUpdateAccessStatus_TelegramID{TelegramID: int64(req.TelegramID)}
		}
		request.UserStatus = utilsKit.Ptr(v1Event.UserStatus(req.UserStatus))
		err = s.publisherSvc.MatcherUpdateAccessSend(ctx, request)
		if err != nil {
			s.logger.Info("publisherSvc.MatcherUpdateAccessSend: failed create event inside UpdateUserProfile", zap.Error(err))
		}
	}

	return nil
}

func (s *Service) GetActivitiesForUser(ctx context.Context, taskCategory domain.TaskCategory, userID domain.UserID) ([]domain.Task, error) { //nolint:gocognit
	items, err := s.repo.GetActivitiesForUser(ctx, taskCategory, userID)
	if err != nil {
		return nil, err
	}

	if taskCategory == domain.TaskCategoryReferralClaim {
		count := s.userSvc.GetCountReferrals(ctx, userID)
		var hasAchState bool
		for i := range items {
			if items[i].Completed {
				continue
			}

			if items[i].Name == "Claim 1" && count >= 1 {
				items[i].Available = true
				continue
			}
			if items[i].Name == "Claim 3" && count >= 3 {
				items[i].Available = true
				continue
			}
			if items[i].Name == "Claim 5" && count >= 5 {
				items[i].Available = true
				continue
			}
			if items[i].Name == "Claim 10" && count >= 10 {
				items[i].Available = true
				hasAchState = true
				continue
			}
		}

		if hasAchState {
			exist, _ := s.rewardSvc.GetUserAchievementStatus(ctx, userID, domain.AchievementTypeInvitedTenUsers)
			if exist == false {
				_ = s.publisherSvc.RewardsAchievementsCreateSend(ctx, &v1Event.RewardAchievementCreateForUser{
					UserID:          uint64(userID),
					AchievementType: uint32(domain.AchievementTypeInvitedTenUsers),
				})
			}
		}
	}

	for i := range items {
		if items[i].WithCountAction() {
			count, err := s.repoRedis.GetUserCountAction(ctx, userID, gameSpinsAction)
			if err != nil {
				return nil, err
			}

			items[i].CurrentCountAction = count
		}

		if items[i].ParentPropertyID != nil && items[i].ParentCompleted == false { // if a parent task not completed skip child tasks
			_, err = s.getPropertyID(ctx, *items[i].ParentPropertyID)
			if err != nil {
				s.logger.Info("GetActivitiesForUser: parent property error", zap.String("title", items[i].Name), zap.Uint32("parent_prop_id", *items[i].ParentPropertyID))
				continue
			}

			if items[i].Data.IsOnchainTask() {
				switch items[i].Data.GetData().(*domain.OnchainActionTask).ChainID {
				case network.TonMainnet:
					items[i].RequiredInfo = utilsKit.Ptr("You need bind Ton Wallet for completion this task")
				}
			}
		}

		if items[i].ShortInfo != nil && items[i].Completed == false && items[i].ParentCompleted {
			parts := strings.Split(*items[i].ShortInfo, "\n")
			if len(parts) > 1 {
				parts[0] = utils.DeletedText(parts[0])
				items[i].ShortInfo = utilsKit.Ptr(strings.Join(parts, "\n"))
			}
		}
	}

	return items, nil
}

type CreateBindPropertyRequest struct {
	Value      string
	UserID     domain.UserID
	PropertyID uint32
}

func (s *Service) BindProperty(ctx context.Context, req CreateBindPropertyRequest) error {
	prop, err := s.getPropertyID(ctx, req.PropertyID)
	switch {
	default:
		return err
	case errors.Is(err, domain.ErrEntityNotFound):
		return domain.ErrEntityNotFound
	case err == nil:
	}

	if !prop.IsActive {
		return domain.ErrEntityNotFound
	}

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	points := prop.Points
	if user.UserPrivilege != nil && user.UserPrivilege.PointerBoost > 0 {
		points += domain.Points(utils.GetValueFromPercentage(uint32(prop.Points), user.UserPrivilege.PointerBoost))
	}

	bindRequest := CreateUserPropertyReq{
		Wallet:       req.Value,
		Points:       points,
		UserID:       req.UserID,
		PropertyID:   prop.ID,
		PropertyData: prop.Data,
	}
	switch prop.PropertyType {
	case domain.PropertyTypeTonWallet:
		err = s.bindTonWallet(ctx, bindRequest)
	case domain.PropertyTypeJoinTwitterChannel,
		domain.PropertyTypeJoinFarcastChannel,
		domain.PropertyTypeLikeTwitterPost:
		err = s.bindWebChannel(ctx, bindRequest)
	case domain.PropertyTypeJoinTelegramChannel:
		err = s.bindTelegramChannel(ctx, bindRequest)
	case domain.PropertyTypeClaim1Friend,
		domain.PropertyTypeClaim3Friend,
		domain.PropertyTypeClaim5Friend,
		domain.PropertyTypeClaim10Friend:
		err = s.bindReferralClaim(ctx, bindRequest)
	case domain.PropertyTypeTonDNS:
		err = s.bindTonNameService(ctx, bindRequest)
	case domain.PropertyTypeGameSpinsAction:
		err = s.bindGameSpinsAction(ctx, bindRequest)
	case domain.PropertyTypeOnchainBalance:
		err = s.bindOnchainBalance(ctx, bindRequest)
	default:
		return domain.ErrPropertyTypeUnknown
	}
	if err != nil {
		return err
	}

	_ = s.userSvc.UpdateUserCacheWithPointsByID(ctx, req.UserID, points)

	err = s.createRewardForReferralsFromTasks(ctx, domain.CreateRewardForReferralsRequest{
		UserID:     req.UserID,
		Points:     prop.Points, // referral doesnt get earning from boosters
		RewardType: prop.PropertyType.ToReward(),
	})
	if err != nil {
		s.logger.Info("BindProperty.createRewardForReferralsFromTasks", zap.Error(err))
	}

	return nil
}

type CreateUserPropertyReq struct {
	PropertyData any // check property data (referral.minimum)
	Wallet       string
	Value        string // email or contract_address, farcaster payload
	TokenID      string
	UserID       domain.UserID
	Points       domain.Points
	PropertyID   uint32
}

func (s *Service) bindTonWallet(ctx context.Context, req CreateUserPropertyReq) error {
	entity := domain.WalletProperty{
		BindObjectType: domain.BindObjectTypeWallet,
		Wallet:         req.Wallet,
	}

	userProperty, err := s.repo.GetUserPropertyByFilterWallet(ctx, entity)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if userProperty.ID > 0 && userProperty.UserID > 0 {
		if userProperty.UserID == req.UserID {
			return domain.ErrPropertyBound
		}

		return domain.ErrPropertyBusy
	}

	bytesProperty, err := json.Marshal(entity)
	if err != nil {
		return err
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       bytesProperty,
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err == nil {
		rawWallet, _ := utils.ConvertAddressToRaw(req.Wallet)
		_ = s.repoIndexer.CreateTonWallet(ctx, domain.CreateTonWalletRequest{
			UserID:           req.UserID,
			TelegramID:       user.TelegramID,
			Wallet:           req.Wallet,
			RawWallet:        rawWallet,
			IsTelegramWallet: true,
		})
		_ = s.userSvc.UpdateUserCacheWithTonWallet(ctx, req.UserID, req.Wallet)
	}

	return nil
}

func (s *Service) bindWebChannel(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       jsoniter.RawMessage(`{"task":"web-redirect"}`),
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) bindTelegramChannel(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	channelTask, ok := req.PropertyData.(*domain.CommunityConditionTask)
	if !ok {
		return nil
	}

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	isMember, err := s.chatsCheckerSvc.IsChatMember(ctx, channelTask.ChatID, user.TelegramID)
	if err != nil {
		return err
	}

	if !isMember {
		return domain.ErrPropertyConditionIgnored
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       jsoniter.RawMessage(`{"task":"tg-channel"}`),
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) bindReferralClaim(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	count := s.userSvc.GetCountReferrals(ctx, req.UserID)
	if count == 0 {
		return domain.ErrPropertyConditionIgnored
	}

	referralClaimTask, ok := req.PropertyData.(*domain.ReferralConditionTask)
	if !ok {
		return nil
	}

	if referralClaimTask.Count > count {
		return domain.ErrPropertyConditionIgnored
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       jsoniter.RawMessage(`{"task":"referral", "need_count":` + strconv.Itoa(int(referralClaimTask.Count)) + `, "have":` + strconv.Itoa(int(count)) + `}`),
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) bindTonNameService(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	userWallet, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	if userWallet.TonWallet == nil {
		return domain.ErrTonWalletEmpty
	}

	nftClaimTask, ok := req.PropertyData.(*domain.OnchainActionTask)
	if !ok {
		return nil
	}

	items, err := s.tonCenterSvc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
		MinterAddress: nftClaimTask.Address,
		OwnerAddress:  *userWallet.TonWallet,
	})
	if err != nil {
		return err
	}

	if len(items) == 0 {
		return domain.ErrPropertyConditionIgnored
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       jsoniter.RawMessage(`{"task":"ton dns"}`),
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) UpdateUserGameSpins(ctx context.Context) error {
	return s.repo.UpdateUserGameSpins(ctx, time.Now().UTC())
}

func (s *Service) CreateGodClean(ctx context.Context, userID domain.UserID) error {
	return s.repo.CreateGodClean(ctx, userID)
}

func (s *Service) bindGameSpinsAction(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	count, _ := s.repoRedis.GetUserCountAction(ctx, req.UserID, gameSpinsAction)
	if count == 0 {
		return domain.ErrPropertyConditionIgnored
	}

	claimTask, ok := req.PropertyData.(*domain.OffchainActionTask)
	if !ok {
		return nil
	}

	if claimTask.Count > count {
		return domain.ErrPropertyConditionIgnored
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       jsoniter.RawMessage(`{"task":"game-spins", "need_count":` + strconv.Itoa(int(claimTask.Count)) + `, "have":` + strconv.Itoa(int(count)) + `}`),
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) UpdateAchievementClaimed(ctx context.Context, userID domain.UserID, achType domain.AchievementType) error {
	ach, err := s.rewardSvc.GetAchievementByType(ctx, achType)
	if err != nil {
		return err
	}

	result, err := s.repo.CheckUserAchievementStatus(ctx, userID, ach.ID)
	if err != nil {
		return err
	}

	if result.Exist == false {
		return domain.ErrAchievementUnavailable
	}

	if result.AlreadyClaimed() {
		return domain.ErrAchievementAlreadyClaimed
	}

	return s.repo.UpdateAchievementClaimed(ctx, userID, ach.ID, result.Points)
}

func (s *Service) GetUserAchievementList(ctx context.Context, userID domain.UserID) ([]domain.Achievement, error) {
	return s.repo.GetAchievementListForUser(ctx, userID, 100)
}

func (s *Service) createRewardForReferralsFromTasks(ctx context.Context, req domain.CreateRewardForReferralsRequest) error {
	if req.Points == 0 {
		return nil
	}

	if req.RewardType == domain.RewardTypeUnknown {
		s.logger.Info("reward type unknown from property Type", zap.Any("req", req))
		return nil
	}

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return nil
		}

		return err
	}

	if user.InvitedBy == nil {
		return nil
	}

	return s.publisherSvc.ReferralsRewardCreateSend(ctx, &v1Event.RewardForReferral{
		Identifier:   &v1Event.RewardForReferral_UserID{UserID: int64(req.UserID)},
		RewardType:   uint32(req.RewardType),
		Earned:       float64(req.Points),
		CurrencyType: uint32(domain.CurrencyTypePoints),
	})
}
