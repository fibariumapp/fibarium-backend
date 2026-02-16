package tgapp

import (
	"context"
	"time"

	"tma-backend/internal/domain"

	v1 "fibarium/go-kit/events/v1"
	"go.uber.org/zap"
)

const gameSpinsAction = "game-spins"

func (s *Service) workerGameSpinsCreateForUser() { //nolint:dupl
	var err error

	for {
		select {
		case <-s.shutdown.Ctx().Done():
			s.logger.Info("workerGameSpinsCreateForUser: successful done")
			return
		case result := <-s.chGameSpinsCreateForUser:
			ctx, cancelCtx := context.WithTimeout(s.shutdown.Ctx(), 10*time.Second)
			_, err = s.repoRedis.UpdateUserCountActionWithCount(ctx, result.UserID, gameSpinsAction, 1)
			if err != nil {
				s.logger.Info("workerGameSpinsCreateForUser: redis update count failed", zap.Error(err))
				cancelCtx()
				continue
			}

			count, err := s.repoRedis.GetUserCountAction(ctx, result.UserID, gameSpinsAction)
			if err != nil {
				s.logger.Info("workerGameSpinsCreateForUser: redis get count failed", zap.Error(err))
				cancelCtx()
				continue
			}

			var achType domain.AchievementType
			if count >= 100 {
				exist, _ := s.rewardSvc.GetUserAchievementStatus(ctx, result.UserID, domain.AchievementTypeHundredSpins)
				if exist == false {
					achType = domain.AchievementTypeHundredSpins
				}
			} else if count >= 300 {
				exist, _ := s.rewardSvc.GetUserAchievementStatus(ctx, result.UserID, domain.AchievementTypeHundredSpins)
				if exist == false {
					achType = domain.AchievementTypeThreeHundredSpins
				}
			}

			if achType > 0 {
				err = s.publisherSvc.RewardsAchievementsCreateSend(ctx, &v1.RewardAchievementCreateForUser{
					UserID:          uint64(result.UserID),
					AchievementType: uint32(achType),
				})
				if err != nil {
					s.logger.Info("workerGameSpinsCreateForUser: RewardsAchievementsCreateSend publisherSvc", zap.Error(err))
				}
			}

			user, err := s.userSvc.GetUserByID(ctx, result.UserID)
			if err != nil {
				s.logger.Info("workerGameSpinsCreateForUser: userSvc.GetUserByID", zap.Error(err), zap.Any("userID", result.UserID))
				cancelCtx()
				continue
			}

			if user.ID > 0 && user.InvitedBy != nil {
				err = s.publisherSvc.ReferralsRewardCreateSend(ctx, &v1.RewardForReferral{
					Identifier:   &v1.RewardForReferral_UserID{UserID: int64(result.UserID)},
					RewardType:   uint32(domain.RewardTypeSpinner),
					Earned:       float64(result.BasePoints),
					CurrencyType: uint32(domain.CurrencyTypePoints),
				})
				if err != nil {
					s.logger.Info("workerGameSpinsCreateForUser: ReferralsRewardCreateSend publisherSvc", zap.Error(err))
				}
			}

			cancelCtx()
		}
	}
}
