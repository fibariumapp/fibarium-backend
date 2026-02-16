package payments

import (
	"context"
	"errors"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/currencies"
	"tma-backend/internal/services/preload/shops"
	"tma-backend/pkg/config"

	"fibarium/go-kit/constants"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/shutdown"

	"github.com/dgraph-io/ristretto"
	"github.com/go-telegram/bot"
	"github.com/google/uuid"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

var (
	ErrCurrencyNotFound        = errors.New("currency not found")
	ErrPaymentAlreadyCompleted = errors.New("payment already completed")
	ErrShopItemNotAvailable    = errors.New("shop item not available")
	ErrProductAlreadyActivated = errors.New("product already activated")
)

type repo interface {
	GetConnection() *pgxpool.Pool

	CreateCurrencies(ctx context.Context, items ...currencies.Currency) error
	GetCurrencyByType(ctx context.Context, currencyType domain.CurrencyType) (domain.Currency, error)
	GetCurrencyList(ctx context.Context, req domain.GetCurrencyListRequest) ([]domain.Currency, error)

	CreateShopItemList(ctx context.Context, items ...shops.ShopItem) error
	GetShopItemList(ctx context.Context, req domain.GetShopItemListRequest) ([]domain.ShopItem, error)
	GetShopItemByID(ctx context.Context, id domain.ShopItemID) (domain.ShopItem, error)

	CreatePaymentInvoice(ctx context.Context, req domain.CreatePaymentInvoiceRequest) error
	GetPaymentStatusByID(ctx context.Context, id domain.PaymentID) (domain.PaymentStatusResponse, error)
	GetPaymentByID(ctx context.Context, id domain.PaymentID) (domain.Payment, error)
	CreatePaymentSuccessful(ctx context.Context, tx pgx.Tx, req domain.CreatePaymentSuccessfulRequest) error
	BuySpinsFromShop(ctx context.Context, tx pgx.Tx, userID domain.UserID, count domain.GameSpinsCount) error
	CreateUserProduct(ctx context.Context, tx pgx.Tx, req domain.CreateUserProductRequest) error
	GetUserProduct(ctx context.Context, userID domain.UserID, shopItemID domain.ShopItemID) (domain.UserProduct, error)
	UpdateUserProduct(ctx context.Context, req domain.UpdateUserProductRequest) error
}

type userSvc interface {
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error
	UpdateUserCacheWithTonWallet(ctx context.Context, id domain.UserID, wallet string) error
	GetCountReferrals(ctx context.Context, userID domain.UserID) uint32
}

type publisherSvc interface {
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
}

type Service struct {
	shutdown      shutdown.Shutdown
	repo          repo
	publisherSvc  publisherSvc
	userSvc       userSvc
	logger        *log.Logger
	cache         *ristretto.Cache
	currencyCache *expirable.LRU[domain.CurrencyType, domain.Currency]
	botSvc        *bot.Bot
	cfg           Config
}

type Config struct {
	ServiceEnvironment constants.ServiceEnvironment
	Bot                config.Bot
}

func New(
	ctx context.Context,
	cfg Config,
	repo repo,
	publisherSvc publisherSvc,
	userSvc userSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		shutdown:      shutdown.New(ctx),
		cfg:           cfg,
		repo:          repo,
		publisherSvc:  publisherSvc,
		logger:        logger,
		userSvc:       userSvc,
		currencyCache: expirable.NewLRU[domain.CurrencyType, domain.Currency](30, nil, 24*time.Hour), //nolint:mnd
	}
}

func (s *Service) CreateBot() error {
	var err error
	s.botSvc, err = bot.New(s.cfg.Bot.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) CreatePreloads(ctx context.Context) error {
	err := s.preloadItemsForPayments(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) getCurrencyByType(ctx context.Context, currencyType domain.CurrencyType) (domain.Currency, error) {
	item, ok := s.currencyCache.Get(currencyType)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repo.GetCurrencyByType(ctx, currencyType)
	if err != nil {
		return item, err
	}

	if item.ID != uuid.Nil {
		s.currencyCache.Add(currencyType, item)
		return item, nil
	}

	return item, domain.ErrEntityNotFound
}

func (s *Service) Stop() {
	if s.botSvc != nil {
		_, _ = s.botSvc.Close(context.Background())
	}
}
