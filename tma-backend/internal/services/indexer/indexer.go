package indexer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	v1 "tma-backend/events/v1"
	"tma-backend/internal/app/tgapp/config"
	"tma-backend/internal/domain"
	"tma-backend/pkg/message"

	"github.com/jackc/pgx/v5"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/network"
	v1Notification "fibarium/notification/pkg/api/notification/v1"

	jsoniter "github.com/json-iterator/go"
	"github.com/puzpuzpuz/xsync/v3"
	"go.uber.org/zap"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1Notification.NotificationEvent) error
	NotificationInternalMsgSend(ctx context.Context, data *v1Notification.NotificationEvent) error
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
	BoosterUserEventSend(_ context.Context, data *v1.BoosterEvent) error
}

type repoIndexer interface {
	GetContracts(ctx context.Context) ([]domain.Contract, error)
	GetUserByRawWallet(ctx context.Context, rawWallet string) (domain.TonWalletUser, error)
}

type repo interface {
	GetBoosterByFilterNFT(ctx context.Context, req domain.BoosterNFT) (domain.Booster, error)
	GetBoosterByID(ctx context.Context, id domain.BoosterID) (domain.Booster, error)
	CreateUserBoosterWithTx(ctx context.Context, tx pgx.Tx, req domain.CreateUserBoosterRequest) error
	GetPropertyByOnchainActionTask(ctx context.Context, req domain.OnchainActionTask) (*domain.Task, error)
	GetUserTaskState(ctx context.Context, taskID uint32, userID domain.UserID) (domain.UserTaskState, error)
	CreateUserProperty(ctx context.Context, req domain.CreateRepoUserPropertyReq) error
	UpsertFibariumFrens(ctx context.Context, tx pgx.Tx, req domain.FibariumFrensNftItem) error
	GetNftCollection(ctx context.Context, collection string) (domain.NftCollection, error)
	GetFibariumFrensList(ctx context.Context) ([]domain.FibariumFrensNftItem, error)
	GetFibariumFrens(ctx context.Context, req domain.GetFibariumFrensRequest) (domain.FibariumFrensNftItem, error)
	StartTx(ctx context.Context) (pgx.Tx, error)
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
}

type tonSvc interface {
	GetNftItemOwner(ctx context.Context, req domain.NFTItemDataRequest) ([]domain.NFTItemData, error)
}

type Service struct {
	publisherSvc  publisherSvc
	repo          repo
	repoIndexer   repoIndexer
	userSvc       userSvc
	tonSvc        tonSvc
	cfg           *config.Config
	logger        *log.Logger
	contracts     *xsync.MapOf[string, domain.Contract]             // ton - raw address
	frens         *xsync.MapOf[string, domain.FibariumFrensNftItem] // ton - raw address
	isInitialized bool
}

func New(
	cfg *config.Config,
	publisherSvc publisherSvc,
	repo repo,
	repoIndexer repoIndexer,
	userSvc userSvc,
	tonSvc tonSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		cfg:          cfg,
		publisherSvc: publisherSvc,
		repo:         repo,
		repoIndexer:  repoIndexer,
		userSvc:      userSvc,
		tonSvc:       tonSvc,
		logger:       logger,
		contracts:    xsync.NewMapOf[string, domain.Contract](),
		frens:        xsync.NewMapOf[string, domain.FibariumFrensNftItem](),
	}
}

func (s *Service) Start(ctx context.Context) error {
	contracts, err := s.repoIndexer.GetContracts(ctx)
	if err != nil {
		return err
	}

	for i := range contracts {
		s.contracts.Store(contracts[i].Address, contracts[i])
	}

	return nil
}

func (s *Service) TonIndexerEventHandler(ctx context.Context, data *v1.TonIndexerEvent) error {
	tonWalletUser, err := s.repoIndexer.GetUserByRawWallet(ctx, data.OwnerRawAddress)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return fmt.Errorf("TonIndexerEventHandler: get ton wallet user: %w %s", err, data.OwnerRawAddress)
	}

	language := domain.UserLanguageEnglish
	if tonWalletUser.UserID > 0 {
		user, err := s.userSvc.GetUserByID(ctx, tonWalletUser.UserID)
		if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
			return fmt.Errorf("TonIndexerEventHandler: get user by id: %w %d", err, tonWalletUser.UserID)
		}

		if user.ID > 0 {
			language = user.UserLanguage
		}
	}

	if data.Type == v1.TonIndexerEventType_TonIndexerEventTypeNftItemTransfer {
		nft := data.GetNftItemData()
		if nft == nil {
			s.logger.Info("TonIndexerEventHandler: empty nft item data for ton indexer event", zap.Any("type", data.Type), zap.Any("hash", data.Hash))
			return nil
		}

		contract, ok := s.contracts.Load(nft.MinterRawAddress)
		if !ok {
			s.logger.Info("TonIndexerEventHandler: minter address is absent in whitelist of contracts", zap.Any("address", nft.MinterRawAddress))
			return nil
		}

		tx, err := s.repo.StartTx(ctx)
		if err != nil {
			return fmt.Errorf("CreateBoosterForUser: start tx: %w", err)
		}
		defer func() {
			if err != nil {
				_ = tx.Rollback(ctx)
			}
		}()

		var prevOwnerNftUserID domain.UserID // if previous NFT owner from Fibarium then userID > 0
		if s.cfg.Frens.Collection == nft.MinterRawAddress {
			nftCollection, err := s.repo.GetNftCollection(ctx, nft.MinterRawAddress)
			if err != nil {
				return fmt.Errorf("TonIndexerEventHandler: get nft collection: %w %s", err, nft.MinterRawAddress)
			}

			frensItem, err := s.getFrensByItemAddress(ctx, data.ContractRawAddress)
			if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
				return fmt.Errorf("TonIndexerEventHandler: get fibarium frens: %w %s", err, data.ContractRawAddress)
			}

			if errors.Is(err, domain.ErrEntityNotFound) {
				var nftAttribute []domain.NftAttribute
				_ = json.Unmarshal(nft.Attributes, &nftAttribute)

				rarity := domain.FibariumFrensRarityCopper
				for i := range nftAttribute {
					if nftAttribute[i].TraitType == "Rarity" {
						rarity = domain.FibariumFrensRarity(toLowerFirstLetter(nftAttribute[i].Value))
					}
				}

				err = s.repo.UpsertFibariumFrens(ctx, tx, domain.FibariumFrensNftItem{
					Address:         data.ContractRawAddress,
					OwnerAddress:    data.OwnerRawAddress,
					Name:            nft.Name,
					Image:           nft.Image,
					Description:     nft.Description,
					Attributes:      nft.Attributes,
					Index:           nft.Index,
					NftCollectionID: nftCollection.ID,
					ChainID:         network.TonMainnet,
					IsActive:        true,
					Rarity:          rarity,
				})
				if err != nil {
					return fmt.Errorf("TonIndexerEventHandler: create frens nft collection: %w", err)
				}
			} else {
				err = s.repo.UpsertFibariumFrens(ctx, tx, domain.FibariumFrensNftItem{
					OwnerAddress: data.OwnerRawAddress,
					Index:        nft.Index,
				})
				if err != nil {
					return fmt.Errorf("TonIndexerEventHandler: update frens nft owner: %w", err)
				}

				prevOwnerUser, err := s.repoIndexer.GetUserByRawWallet(ctx, frensItem.OwnerAddress)
				if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
					return fmt.Errorf("TonIndexerEventHandler: get previous ton owner user: %w %s", err, frensItem.OwnerAddress)
				}
				prevOwnerNftUserID = prevOwnerUser.UserID
			}

			s.frens.Delete(data.ContractRawAddress)

			defer func() {
				if err != nil {
					msg := message.FrensNftReceived(tonWalletUser.Wallet, nft.Name, nft.Description, nftTonViewerNftSection(tonWalletUser.Wallet))
					_ = s.sendNotification(ctx, msg.GetText(language), tonWalletUser.TelegramID, nftFrensFullPath(s.cfg.StaticFile.BaseURL, nft.Image))
				}
			}()
		}

		if contract.ContractPropData.HasBooster {
			booster, err := s.repo.GetBoosterByFilterNFT(ctx, domain.BoosterNFT{
				CollectionAddress: nft.MinterRawAddress,
				ChainID:           uint32(network.TonMainnet),
			})
			if err != nil {
				return fmt.Errorf("TonIndexerEventHandler: get booster by filter nft: %w %s", err, nft.MinterRawAddress)
			}

			if prevOwnerNftUserID > 0 {
				err = s.publisherSvc.BoosterUserEventSend(context.Background(), &v1.BoosterEvent{
					UserId:           uint64(prevOwnerNftUserID),
					BoosterId:        uint64(booster.ID),
					BoosterEventType: v1.BoosterEventType_BoosterEventTypeRemove,
				})
				if err != nil {
					return fmt.Errorf("TonIndexerEventHandler: publish user booster event for prevNftOwner: %w", err)
				}
			}

			if tonWalletUser.UserID > 0 {
				startedAt, completedAt := booster.GetTimeRange(time.Now().UTC())
				err = s.repo.CreateUserBoosterWithTx(ctx, tx, domain.CreateUserBoosterRequest{
					UserID:      tonWalletUser.UserID,
					BoosterID:   booster.ID,
					StartedAt:   startedAt,
					CompletedAt: completedAt,
					Status:      domain.UserBoosterStatusPending,
				})
				if err != nil {
					return fmt.Errorf("TonIndexerEventHandler: create user booster request: %w %s", err, nft.MinterRawAddress)
				}

				if startedAt == nil {
					err = s.publisherSvc.BoosterUserEventSend(context.Background(), &v1.BoosterEvent{
						UserId:           uint64(tonWalletUser.UserID),
						BoosterId:        uint64(booster.ID),
						BoosterEventType: v1.BoosterEventType_BoosterEventTypeCreate,
					})
					if err != nil {
						s.logger.Error("TonIndexerEventHandler: publish booster event", zap.Error(err))
					}
				}
			}
		}

		if tonWalletUser.UserID > 0 && contract.ContractPropData.HasTask {
			task, err := s.repo.GetPropertyByOnchainActionTask(ctx, domain.OnchainActionTask{
				Address: nft.MinterRawAddress,
				ChainID: network.TonMainnet,
			})
			if err != nil {
				return fmt.Errorf("TonIndexerEventHandler: get property by onchain action task: %w %s", err, nft.MinterRawAddress)
			}

			state, err := s.repo.GetUserTaskState(ctx, task.ID, tonWalletUser.UserID)
			if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
				return fmt.Errorf("TonIndexerEventHandler: get user task state: %w %d", err, tonWalletUser.UserID)
			}

			if state.ID == 0 {
				err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
					UserID:     tonWalletUser.UserID,
					PropertyID: task.ID,
					Data:       jsoniter.RawMessage(`{"task":"nft-frens"}`),
					Points:     task.Points,
					WithTx:     tx,
				})
				if err != nil {
					return fmt.Errorf("TonIndexerEventHandler: create user property %w task: %d", err, task.ID)
				}

				defer func() {
					if err != nil {
						err = s.createRewardForReferralsFromTasks(ctx, domain.CreateRewardForReferralsRequest{
							UserID:     tonWalletUser.UserID,
							Points:     task.Points,
							RewardType: domain.RewardTypeTask,
						})
					}
				}()

				defer func() {
					if err != nil {
						msg := message.TaskSuccessfulCompleted(task.Points)
						_ = s.sendNotification(ctx, msg.GetText(language), tonWalletUser.TelegramID, "")
					}
				}()
			}
		}

		err = tx.Commit(ctx)
		if err != nil {
			return fmt.Errorf("TonIndexerEventHandler: commit tx: %w", err)
		}
	}

	return nil
}

func (s *Service) sendNotification(
	ctx context.Context,
	msg string,
	telegramID domain.TelegramID,
	backgroundImage string,
) error {
	data := &v1Notification.NotificationEvent{
		Text:      msg,
		Service:   v1Notification.ExternalService_Telegram,
		Type:      v1Notification.MessageType_PersonalMessage,
		ParseMode: v1Notification.ParseMode_Markdown,
		TgPayload: &v1Notification.TgPayload{
			DisableNotification:   false,
			DisableWebPagePreview: true,
		},
		CreatedAt:  time.Now().UTC().Unix(),
		TelegramID: int64(telegramID),
	}

	if backgroundImage != "" && strings.HasPrefix(backgroundImage, "https://") {
		data.BackgroundImage = &backgroundImage
	}

	return s.publisherSvc.NotificationPersonalMsgSend(ctx, data)
}

func (s *Service) createRewardForReferralsFromTasks(ctx context.Context, req domain.CreateRewardForReferralsRequest) error {
	if req.Points == 0 {
		return nil
	}

	if req.RewardType == domain.RewardTypeUnknown {
		s.logger.Info("indexer: reward type unknown from property Type", zap.Any("req", req))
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

func nftTonViewerNftSection(address string) string {
	return fmt.Sprintf("https://tonviewer.com/%s?section=nfts", address)
}

func nftFrensFullPath(baseURL, image string) string {
	return fmt.Sprintf("%s/frens/%s", baseURL, image)
}

func toLowerFirstLetter(s string) string {
	if len(s) == 0 {
		return s
	}

	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func (s *Service) getFrensByItemAddress(ctx context.Context, itemAddress string) (domain.FibariumFrensNftItem, error) {
	item, ok := s.frens.Load(itemAddress)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repo.GetFibariumFrens(ctx, domain.GetFibariumFrensRequest{
		ItemAddress: itemAddress,
	})
	if err != nil {
		return item, err
	}

	if item.ID > 0 {
		s.frens.Store(itemAddress, item)
		return item, nil
	}

	return item, domain.ErrEntityNotFound
}
