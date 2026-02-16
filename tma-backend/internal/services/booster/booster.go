package booster

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/message"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jackc/pgx/v5"
	"fibarium/go-kit/utils"
	v1 "fibarium/notification/pkg/api/notification/v1"
	"go.uber.org/zap"

	"fibarium/go-kit/log"
)

var defaultUserPrivilege = domain.UserPrivilege{
	MinWithdrawalUSD: 40,
	MaxTonWallets:    1,
}

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
}

type repo interface {
	StartTx(ctx context.Context) (pgx.Tx, error)

	GetBoosterByID(ctx context.Context, id domain.BoosterID) (domain.Booster, error)
	GetUserPrivilegesByUserID(ctx context.Context, userID domain.UserID) (domain.UserPrivilege, error)
	GetUserBoosters(ctx context.Context, req domain.GetUserBoostersRequest) ([]domain.UserBooster, error)
	GetUserBooster(ctx context.Context, userID domain.UserID, boosterID domain.BoosterID) (domain.UserBooster, error)

	CreateUserBooster(ctx context.Context, req domain.CreateUserBoosterRequest) error

	UpdateUserBoosterWithTx(ctx context.Context, tx pgx.Tx, req domain.UpdateUserBoosterRequest) error
	UpsertUserPrivilegesWithTx(ctx context.Context, tx pgx.Tx, req domain.CreateUserPrivilegesRequest) error
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
	InvalidateCache(_ context.Context, id domain.UserID)
}

type Service struct {
	publisherSvc publisherSvc
	repo         repo
	userSvc      userSvc
	logger       *log.Logger
	boosterCache *expirable.LRU[domain.BoosterID, domain.Booster]
}

func New(
	publisherSvc publisherSvc,
	repo repo,
	userSvc userSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		publisherSvc: publisherSvc,
		repo:         repo,
		userSvc:      userSvc,
		logger:       logger,
		boosterCache: expirable.NewLRU[domain.BoosterID, domain.Booster](30, nil, time.Hour),
	}
}

func (s *Service) HandleBoosterForUser(ctx context.Context, req domain.HandleUserBoosterRequest) error {
	if req.Status == domain.UserBoosterStatusActive {
		return s.CreateBoosterForUser(ctx, req)
	} else if req.Status == domain.UserBoosterStatusRemoved {
		return s.RemoveBoosterForUser(ctx, req)
	}

	s.logger.Info("HandleBoosterForUser: unknown user booster status", zap.Int("status", int(req.Status)))

	return nil
}

func (s *Service) CreateBoosterForUser(ctx context.Context, req domain.HandleUserBoosterRequest) error {
	startedAt := time.Now().UTC()

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: get user: %w userID = %d", err, req.UserID)
	}

	booster, err := s.getBoosterByID(ctx, req.BoosterID)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: get booster by id %w boosterID = %d", err, req.BoosterID)
	}

	if booster.IsActive == false {
		s.logger.Info("CreateBoosterForUser: booster status inactive", zap.Uint32("id", uint32(req.BoosterID)))

		return nil
	}

	userBooster, err := s.repo.GetUserBooster(ctx, req.UserID, req.BoosterID)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: get user booster %w userID = %d boosterID = %d", err, req.UserID, req.BoosterID)
	}

	if userBooster.CanBeStarted(startedAt) == false {
		s.logger.Info("CreateBoosterForUser: userBooster can be started because now() < started_at", zap.Uint32("boosterID", uint32(req.BoosterID)))

		return nil
	}

	if userBooster.Status == domain.UserBoosterStatusActive ||
		userBooster.Status == domain.UserBoosterStatusRemoved {
		s.logger.Info("CreateBoosterForUser: userBooster status invalid for starting (already active or removed)", zap.Uint32("userBoosterID", userBooster.ID), zap.Uint32("status", uint32(userBooster.Status)))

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

	if userBooster.Completed(startedAt) {
		r := domain.UpdateUserBoosterRequest{
			ID:     userBooster.ID,
			Status: domain.UserBoosterStatusRemoved,
		}
		err = s.repo.UpdateUserBoosterWithTx(ctx, tx, r)
		if err != nil {
			return fmt.Errorf("CreateBoosterForUser: update user booster status (completed): %w %+v", err, r)
		}

		return tx.Commit(ctx)
	}

	boosters, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
		UserID:   req.UserID,
		Limit:    100,
		Statuses: []domain.UserBoosterStatus{domain.UserBoosterStatusActive},
	})
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: get user boosters: %w", err)
	}

	for i := range boosters {
		b, err := s.getBoosterByID(ctx, boosters[i].BoosterID)
		if err != nil {
			return fmt.Errorf("StartUserBooster: failed fetch booster by id %d: %w", boosters[i].BoosterID, err)
		}

		boosters[i].Booster = &b
	}

	upgrade, successful, err := s.StartUserBooster(boosters, booster)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: CalculateCreateUserPrivileges: %w userID = %d", err, req.UserID)
	}

	updateBoosterRequest := domain.UpdateUserBoosterRequest{
		ID:     userBooster.ID,
		Status: domain.UserBoosterStatusDisabled,
	}
	if successful { // update user privileges
		createPrivilegesReq := domain.CreateUserPrivilegesRequest{
			UserID:                req.UserID,
			PointerBoost:          upgrade.PointerBoost,
			MinWithdrawalUsd:      upgrade.MinWithdrawalUsd,
			HasWithdrawalPriority: upgrade.HasWithdrawalPriority,
			MaxTonWallets:         upgrade.MaxTonWallets,
		}
		err = s.repo.UpsertUserPrivilegesWithTx(ctx, tx, createPrivilegesReq)
		if err != nil {
			return fmt.Errorf("CreateBoosterForUser: upsert user privileges: %w %+v", err, createPrivilegesReq)
		}

		updateBoosterRequest.Status = domain.UserBoosterStatusActive
		if booster.LifeTime > 0 {
			updateBoosterRequest.CompletedAt = utils.Ptr(time.Now().UTC().Add(time.Duration(booster.LifeTime) * time.Second))
		}

		if len(upgrade.DeactivateUserBoosterID) > 0 {
			for i := range upgrade.DeactivateUserBoosterID {
				disableReq := domain.UpdateUserBoosterRequest{
					ID:     upgrade.DeactivateUserBoosterID[i],
					Status: domain.UserBoosterStatusDisabled,
				}
				err = s.repo.UpdateUserBoosterWithTx(ctx, tx, disableReq)
				if err != nil {
					return fmt.Errorf("CreateBoosterForUser: deactive previous user booster: %w %+v", err, disableReq)
				}
			}
		}
	}

	err = s.repo.UpdateUserBoosterWithTx(ctx, tx, updateBoosterRequest)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: update user booster status: %w %+v", err, updateBoosterRequest)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: commit tx: %w", err)
	}

	if successful { // send a notification if tx.Commit = ok
		currentPrivileges := defaultUserPrivilege
		if user.UserPrivilege != nil {
			currentPrivileges = *user.UserPrivilege
		}

		s.userSvc.InvalidateCache(ctx, req.UserID) // delete user cache with privileges

		msg := message.UpdateBoostInfo(domain.UserPrivilegeCompare{
			CurrentPointerBoost:      upgrade.PointerBoost,
			PreviousPointerBoost:     currentPrivileges.PointerBoost,
			CurrentMinWithdrawalUSD:  upgrade.MinWithdrawalUsd,
			PreviousMinWithdrawalUSD: currentPrivileges.MinWithdrawalUSD,
			CurrentMaxTonWallets:     upgrade.MaxTonWallets,
			PreviousMaxTonWallets:    currentPrivileges.MaxTonWallets,
		})
		_ = s.sendPersonalMessage(msg.GetText(user.UserLanguage), user.TelegramID)
	}

	return nil
}

func (s *Service) RemoveBoosterForUser(ctx context.Context, req domain.HandleUserBoosterRequest) error {
	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: get user: %w userID = %d", err, req.UserID)
	}

	booster, err := s.getBoosterByID(ctx, req.BoosterID)
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: get booster by id %w boosterID = %d", err, req.BoosterID)
	}

	userBooster, err := s.repo.GetUserBooster(ctx, req.UserID, req.BoosterID)
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: get user booster %w userID = %d boosterID = %d", err, req.UserID, req.BoosterID)
	}

	if userBooster.Status == domain.UserBoosterStatusRemoved {
		s.logger.Info("DisableBoosterForUser: userBooster already removed", zap.Uint32("boosterID", uint32(req.BoosterID)), zap.Uint32("status", uint32(userBooster.Status)))

		return nil
	}

	tx, err := s.repo.StartTx(ctx)
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: start tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Commit(ctx)
		}
	}()

	boosters, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
		UserID: req.UserID,
		Limit:  100,
		Statuses: []domain.UserBoosterStatus{
			domain.UserBoosterStatusActive,
			domain.UserBoosterStatusDisabled,
		},
	})
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: get user boosters: %w", err)
	}

	for i := range boosters {
		b, err := s.getBoosterByID(ctx, boosters[i].BoosterID)
		if err != nil {
			return fmt.Errorf("DisableBoosterForUser: failed fetch booster by id %d: %w", boosters[i].BoosterID, err)
		}

		boosters[i].Booster = &b
	}

	userBooster.Booster = &booster
	upgrade, successful, err := s.DisableUserBooster(boosters, userBooster)
	if err != nil {
		return fmt.Errorf("DisableBoosterForUser: CalculateCreateUserPrivileges: %w userID = %d", err, req.UserID)
	}

	updateBoosterRequest := domain.UpdateUserBoosterRequest{
		ID:     userBooster.ID,
		Status: domain.UserBoosterStatusActive,
	}
	if successful { // update user privileges
		createPrivilegesReq := domain.CreateUserPrivilegesRequest{
			UserID:                req.UserID,
			PointerBoost:          upgrade.PointerBoost,
			MinWithdrawalUsd:      upgrade.MinWithdrawalUsd,
			HasWithdrawalPriority: upgrade.HasWithdrawalPriority,
			MaxTonWallets:         upgrade.MaxTonWallets,
		}
		err = s.repo.UpsertUserPrivilegesWithTx(ctx, tx, createPrivilegesReq)
		if err != nil {
			return fmt.Errorf("DisableBoosterForUser: upsert user privileges: %w %+v", err, createPrivilegesReq)
		}

		updateBoosterRequest.Status = domain.UserBoosterStatusRemoved

		if len(upgrade.DeactivateUserBoosterID) > 0 {
			for i := range upgrade.DeactivateUserBoosterID {
				disableReq := domain.UpdateUserBoosterRequest{
					ID:     upgrade.DeactivateUserBoosterID[i],
					Status: domain.UserBoosterStatusDisabled,
				}
				err = s.repo.UpdateUserBoosterWithTx(ctx, tx, disableReq)
				if err != nil {
					return fmt.Errorf("DisableBoosterForUser: deactive previous user booster: %w %+v", err, disableReq)
				}
			}
		}
	}

	err = s.repo.UpdateUserBoosterWithTx(ctx, tx, updateBoosterRequest)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: update user booster status: %w %+v", err, updateBoosterRequest)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("CreateBoosterForUser: commit tx: %w", err)
	}

	if successful { // send notification if tx.Commit = ok
		currentPrivileges := defaultUserPrivilege
		if user.UserPrivilege != nil {
			currentPrivileges = *user.UserPrivilege
		}

		s.userSvc.InvalidateCache(ctx, req.UserID) // delete user cache with privileges

		msg := message.UpdateBoostInfo(domain.UserPrivilegeCompare{
			CurrentPointerBoost:      upgrade.PointerBoost,
			PreviousPointerBoost:     currentPrivileges.PointerBoost,
			CurrentMinWithdrawalUSD:  upgrade.MinWithdrawalUsd,
			PreviousMinWithdrawalUSD: currentPrivileges.MinWithdrawalUSD,
			CurrentMaxTonWallets:     upgrade.MaxTonWallets,
			PreviousMaxTonWallets:    currentPrivileges.MaxTonWallets,
		})
		_ = s.sendPersonalMessage(msg.GetText(user.UserLanguage), user.TelegramID)
	}

	return nil
}

func (s *Service) sendPersonalMessage(text string, telegramID domain.TelegramID) error {
	userMsg := &v1.NotificationEvent{
		Text:      text,
		Service:   v1.ExternalService_Telegram,
		Type:      v1.MessageType_PersonalMessage,
		ParseMode: v1.ParseMode_Markdown,
		TgPayload: &v1.TgPayload{
			DisableNotification:   false,
			DisableWebPagePreview: true,
		},
		CreatedAt:  time.Now().UTC().Unix(),
		TelegramID: int64(telegramID),
	}

	return s.publisherSvc.NotificationPersonalMsgSend(context.Background(), userMsg)
}

type CalculationUserBoosterResponse struct {
	DeactivateUserBoosterID []uint32 // can be reused in future
	RemoveUserBoosterID     []uint32 // can not be reuse in future
	EnabledUserBoosterID    []uint32
	PointerBoost            uint32 // +5%, +10%, +15%
	MinWithdrawalUsd        uint32
	MaxTonWallets           uint32
	Success                 bool `json:"success"`
	HasWithdrawalPriority   bool
}

func (s *Service) StartUserBooster(
	items []domain.UserBooster,
	booster domain.Booster,
) (CalculationUserBoosterResponse, bool, error) {
	var err error
	var result CalculationUserBoosterResponse
	bestBoosters := make(map[domain.BoosterGroup]*domain.Booster)
	var currentBestBoosterUser domain.UserBooster // in my group

	for _, userBooster := range items {
		iteration := userBooster.Booster
		if iteration == nil {
			panic("StartUserBooster: booster cant be nil")
		}

		if iteration.IsActive == false {
			result.DeactivateUserBoosterID = append(result.DeactivateUserBoosterID, userBooster.ID)
			continue
		}

		current, exists := bestBoosters[iteration.BoosterGroup]
		if !exists || iteration.PriorityInGroup > current.PriorityInGroup {
			bestBoosters[iteration.BoosterGroup] = iteration

			if iteration.BoosterGroup == booster.BoosterGroup {
				currentBestBoosterUser = userBooster
			}
		}
	}

	bestBooster, ok := bestBoosters[booster.BoosterGroup]
	if ok && bestBooster.PriorityInGroup >= booster.PriorityInGroup {
		if len(result.DeactivateUserBoosterID) > 0 {
			err = calculateUserBooster(bestBoosters, &result)

			return result, true, err
		}

		return result, false, nil
	}

	if bestBooster != nil {
		result.DeactivateUserBoosterID = append(result.DeactivateUserBoosterID, currentBestBoosterUser.ID)
	}

	bestBoosters[booster.BoosterGroup] = &booster

	err = calculateUserBooster(bestBoosters, &result)

	return result, true, err
}

func (s *Service) DisableUserBooster(
	items []domain.UserBooster, // active + disabled
	booster domain.UserBooster, // drop (active, disabled)
) (CalculationUserBoosterResponse, bool, error) {
	var err error
	var result CalculationUserBoosterResponse
	bestBoosters := make(map[domain.BoosterGroup]*domain.Booster)
	var prevUserBooster *domain.UserBooster

	for i := range items {
		iteration := items[i].Booster

		if iteration.IsActive == false {
			result.DeactivateUserBoosterID = append(result.DeactivateUserBoosterID, items[i].ID)
			continue
		}

		if booster.Status == domain.UserBoosterStatusDisabled && items[i].ID == booster.ID {
			continue
		}

		current, exists := bestBoosters[iteration.BoosterGroup]
		if !exists || iteration.PriorityInGroup > current.PriorityInGroup {
			bestBoosters[iteration.BoosterGroup] = iteration

			if current != nil && iteration.ID == booster.BoosterID {
				prevUserBooster = &items[i]
			}
		}
	}

	bestBooster, ok := bestBoosters[booster.Booster.BoosterGroup]
	if ok && bestBooster.PriorityInGroup > booster.Booster.PriorityInGroup || booster.Status == domain.UserBoosterStatusDisabled {
		if len(result.DeactivateUserBoosterID) > 0 {
			err = calculateUserBooster(bestBoosters, &result)

			return result, true, err
		}

		return result, false, nil
	}

	if prevUserBooster == nil {
		delete(bestBoosters, booster.Booster.BoosterGroup)
	} else {
		bestBoosters[booster.Booster.BoosterGroup] = prevUserBooster.Booster
		result.EnabledUserBoosterID = append(result.EnabledUserBoosterID, prevUserBooster.ID)
	}

	err = calculateUserBooster(bestBoosters, &result)

	return result, true, err
}

func (s *Service) getBoosterByID(ctx context.Context, id domain.BoosterID) (domain.Booster, error) {
	item, ok := s.boosterCache.Get(id)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repo.GetBoosterByID(ctx, id)
	if err != nil {
		return item, err
	}

	if item.ID > 0 {
		s.boosterCache.Add(item.ID, item)
		return item, nil
	}

	return item, domain.ErrEntityNotFound
}

func calculateUserBooster(
	bestBoosters map[domain.BoosterGroup]*domain.Booster,
	result *CalculationUserBoosterResponse,
) error {
	var err error

	minWithdrawUSD := defaultUserPrivilege.MinWithdrawalUSD
	maxTonWallets := defaultUserPrivilege.MaxTonWallets
	var hasWithdrawalPriority bool
	for _, b := range bestBoosters {
		var localMinWithdrawUSD uint32
		var localHpw bool
		switch b.Type {
		case domain.BoosterTypeFrensBronze,
			domain.BoosterTypeFrensSilver,
			domain.BoosterTypeFrensGold:
			action := b.Data.(domain.BoosterFrensPayload)
			result.PointerBoost += action.PointerBoost
			localMinWithdrawUSD = action.MinWithdrawalUSD
			localHpw = action.HasPriorityWithdraw
		default:
			err = fmt.Errorf("calculateUserBooster: unknown booster type %d", b.Type)
		}
		if err != nil {
			return err
		}

		if minWithdrawUSD > localMinWithdrawUSD {
			minWithdrawUSD = localMinWithdrawUSD
		}

		if localHpw {
			hasWithdrawalPriority = true
		}
	}

	result.MinWithdrawalUsd = minWithdrawUSD
	result.HasWithdrawalPriority = hasWithdrawalPriority
	result.MaxTonWallets = maxTonWallets

	return nil
}
