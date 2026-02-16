package tgapp

import (
	"context"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"
)

func (s *Service) GetGameSpinsList(ctx context.Context) ([]domain.GameSpinItem, error) {
	if len(s.spinList) > 0 {
		return s.spinList, nil
	}

	items, err := s.repo.GetGameSpinsList(ctx)
	if err != nil {
		return nil, err
	}
	s.spinList = items

	return items, nil
}

func (s *Service) GameSpinsCreateForUser(ctx context.Context, userID domain.UserID) (domain.GameSpinsCreateForUserResponse, error) {
	spinInfo, err := s.repo.GetTelegramUserGameSpins(ctx, userID)
	if err != nil {
		return domain.GameSpinsCreateForUserResponse{}, err
	}

	if spinInfo.GameSpinsCount == 0 {
		return domain.GameSpinsCreateForUserResponse{}, errors.New("no user game spins found")
	}

	user, err := s.userSvc.GetUserByID(ctx, userID)
	if err != nil {
		return domain.GameSpinsCreateForUserResponse{}, err
	}

	item := s.spinList.Spin()

	bonusPoints := item.Points
	basePoints := item.Points
	if user.UserPrivilege != nil && user.UserPrivilege.PointerBoost > 0 {
		bonusPoints += domain.Points(utils.GetValueFromPercentage(uint32(bonusPoints), user.UserPrivilege.PointerBoost))
	}
	item.Points = bonusPoints

	spinsCount, err := s.repo.GameSpinsCreateForUser(ctx, userID, spinInfo.GameSpinsCount, item)
	if err != nil {
		return domain.GameSpinsCreateForUserResponse{}, err
	}

	_ = s.userSvc.UpdateUserCacheWithPointsByID(ctx, userID, bonusPoints)

	s.chGameSpinsCreateForUser <- gameSpinsCreateForUserResult{
		UserID:      userID,
		BonusPoints: bonusPoints,
		BasePoints:  basePoints,
	}

	return domain.GameSpinsCreateForUserResponse{
		DelaySeconds: 5,
		SpinsCount:   spinsCount,
		Points:       bonusPoints,
		SpinID:       item.ID,
	}, nil
}
