package tgapp

import (
	"context"
	"time"

	"tma-backend/internal/domain"

	"go.uber.org/zap"
)

func (s *Service) WorkerStartBooster(ctx context.Context) error {
	startedAt := time.Now().UTC()

	items, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
		WithStarted: true,
		CurrentTime: startedAt,
		Statuses:    []domain.UserBoosterStatus{domain.UserBoosterStatusPending},
	})
	if err != nil {
		return err
	}

	for _, item := range items {
		err = s.boosterSvc.CreateBoosterForUser(ctx, domain.HandleUserBoosterRequest{
			UserID:    item.UserID,
			BoosterID: item.BoosterID,
			Status:    domain.UserBoosterStatusActive,
		})
		if err != nil {
			s.logger.Error("WorkerStartBooster.CreateBoosterForUser", zap.Any("item", item), zap.Error(err))
		}
	}

	if len(items) > 0 {
		s.logger.Info("WorkerStartBooster statistics", zap.Int("count", len(items)), zap.String("duration", time.Since(startedAt).String()))
	}

	return nil
}

func (s *Service) WorkerDisableBooster(ctx context.Context) error {
	startedAt := time.Now().UTC()

	items, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
		WithCompleted: true,
		CurrentTime:   startedAt,
		Statuses: []domain.UserBoosterStatus{
			domain.UserBoosterStatusActive,
			domain.UserBoosterStatusDisabled,
		},
	})
	if err != nil {
		return err
	}

	for _, item := range items {
		err = s.boosterSvc.RemoveBoosterForUser(ctx, domain.HandleUserBoosterRequest{
			UserID:    item.UserID,
			BoosterID: item.BoosterID,
			Status:    domain.UserBoosterStatusRemoved,
		})
		if err != nil {
			s.logger.Error("WorkerDisableBooster.DisableBoosterForUser", zap.Any("item", item), zap.Error(err))
		}
	}

	if len(items) > 0 {
		s.logger.Info("WorkerDisableBooster statistics", zap.Int("count", len(items)), zap.String("duration", time.Since(startedAt).String()))
	}

	return nil
}
