package postgres_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/boosters"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
	"fibarium/go-kit/utils"
)

func createBooster() boosters.Booster {
	return boosters.Booster{
		Name:            uuid.NewString(),
		PropData:        jsoniter.RawMessage("{}"),
		WarmupTime:      rand.Uint32N(100) + 1,
		LifeTime:        rand.Uint32N(100) + 1,
		Type:            uint32(domain.BoosterTypeFrensGold),
		BoosterGroup:    uint32(domain.BoosterGroupFrens),
		PriorityInGroup: rand.Uint32N(100) + 1,
		IsActive:        true,
	}
}

func (s *TestSuite) TestCreateBooster() {
	s.Run("test TestCreateBooster: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate boosters cascade")
		s.NoError(err)

		items := []boosters.Booster{createBooster()}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		item, err := s.repo.GetBoosterByID(ctx, domain.BoosterID(result.ID))
		s.NoError(err)
		s.Equal(result.Name, item.Name)
		s.Equal(result.WarmupTime, item.WarmupTime)
		s.Equal(result.LifeTime, item.LifeTime)
		s.Equal(result.Type, uint32(item.Type))
		s.Equal(result.BoosterGroup, uint32(item.BoosterGroup))
		s.Equal(result.PriorityInGroup, item.PriorityInGroup)
		s.Equal(result.IsActive, item.IsActive)
	})

	s.Run("test TestCreateBooster: positive case with same type", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate boosters cascade")
		s.NoError(err)

		booster := createBooster()
		items := []boosters.Booster{booster, booster}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		item, err := s.repo.GetBoosterByID(ctx, domain.BoosterID(result.ID))
		s.NoError(err)
		s.Equal(result.Name, item.Name)
		s.Equal(result.WarmupTime, item.WarmupTime)
		s.Equal(result.LifeTime, item.LifeTime)
		s.Equal(result.Type, uint32(item.Type))
		s.Equal(result.BoosterGroup, uint32(item.BoosterGroup))
		s.Equal(result.PriorityInGroup, item.PriorityInGroup)
		s.Equal(result.IsActive, item.IsActive)
	})
}

func (s *TestSuite) TestCreateUserBooster() {
	s.Run("test TestCreateUserBooster: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		items := []boosters.Booster{createBooster()}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		createUserBoosterReq := domain.CreateUserBoosterRequest{
			UserID:    userID,
			BoosterID: domain.BoosterID(result.ID),
			Status:    domain.UserBoosterStatusDisabled,
		}
		err = s.repo.CreateUserBooster(ctx, createUserBoosterReq)
		s.NoError(err)

		item, err := s.repo.GetUserBooster(ctx, createUserBoosterReq.UserID, createUserBoosterReq.BoosterID)
		s.NoError(err)
		s.Equal(createUserBoosterReq.UserID, item.UserID)
		s.Equal(createUserBoosterReq.BoosterID, item.BoosterID)
		s.Equal(createUserBoosterReq.Status, item.Status)
	})
}

func (s *TestSuite) TestGetUserBoosters() {
	s.Run("test GetUserBoosters: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate user_boosters cascade")
		s.NoError(err)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		items := []boosters.Booster{createBooster()}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		createUserBoosterReq := domain.CreateUserBoosterRequest{
			UserID:    userID,
			BoosterID: domain.BoosterID(result.ID),
			Status:    domain.UserBoosterStatusDisabled,
		}
		err = s.repo.CreateUserBooster(ctx, createUserBoosterReq)
		s.NoError(err)

		boosterList, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
			UserID:   userID,
			Limit:    100,
			Statuses: []domain.UserBoosterStatus{domain.UserBoosterStatusDisabled},
		})
		s.NoError(err)
		s.NotEmpty(boosterList)
		s.Equal(createUserBoosterReq.UserID, boosterList[0].UserID)
		s.Equal(createUserBoosterReq.BoosterID, boosterList[0].BoosterID)
		s.Equal(createUserBoosterReq.Status, boosterList[0].Status)
		s.Equal(createUserBoosterReq.StartedAt, boosterList[0].StartedAt)
		s.Equal(createUserBoosterReq.CompletedAt, boosterList[0].CompletedAt)
	})

	s.Run("test GetUserBoosters: positive case with started_at", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate user_boosters cascade")
		s.NoError(err)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		items := []boosters.Booster{createBooster()}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		createUserBoosterReq := domain.CreateUserBoosterRequest{
			UserID:    userID,
			BoosterID: domain.BoosterID(result.ID),
			Status:    domain.UserBoosterStatusPending,
			StartedAt: utils.Ptr(time.Now().UTC().Add(-1 * time.Minute)),
		}
		err = s.repo.CreateUserBooster(ctx, createUserBoosterReq)
		s.NoError(err)

		boosterList, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
			UserID:      userID,
			Limit:       100,
			Statuses:    []domain.UserBoosterStatus{domain.UserBoosterStatusPending},
			WithStarted: true,
			CurrentTime: time.Now().UTC(),
		})
		s.NoError(err)
		s.NotEmpty(boosterList)
		s.Equal(createUserBoosterReq.UserID, boosterList[0].UserID)
		s.Equal(createUserBoosterReq.BoosterID, boosterList[0].BoosterID)
		s.Equal(createUserBoosterReq.Status, boosterList[0].Status)
		s.Equal(createUserBoosterReq.StartedAt.UTC(), boosterList[0].StartedAt.UTC())
		s.Equal(createUserBoosterReq.CompletedAt, boosterList[0].CompletedAt)
	})

	s.Run("test GetUserBoosters: positive case with completed_at", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate user_boosters cascade")
		s.NoError(err)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		items := []boosters.Booster{createBooster()}
		err = s.repo.CreateBoosters(ctx, items...)
		s.NoError(err)
		result := items[0]

		createUserBoosterReq := domain.CreateUserBoosterRequest{
			UserID:      userID,
			BoosterID:   domain.BoosterID(result.ID),
			Status:      domain.UserBoosterStatusPending,
			CompletedAt: utils.Ptr(time.Now().UTC().Add(-1 * time.Minute)),
		}
		err = s.repo.CreateUserBooster(ctx, createUserBoosterReq)
		s.NoError(err)

		boosterList, err := s.repo.GetUserBoosters(ctx, domain.GetUserBoostersRequest{
			UserID:        userID,
			Limit:         100,
			Statuses:      []domain.UserBoosterStatus{domain.UserBoosterStatusPending},
			WithCompleted: true,
			CurrentTime:   time.Now().UTC(),
		})
		s.NoError(err)
		s.NotEmpty(boosterList)
		s.Equal(createUserBoosterReq.UserID, boosterList[0].UserID)
		s.Equal(createUserBoosterReq.BoosterID, boosterList[0].BoosterID)
		s.Equal(createUserBoosterReq.Status, boosterList[0].Status)
		s.Equal(createUserBoosterReq.StartedAt, boosterList[0].StartedAt)
		s.Equal(createUserBoosterReq.CompletedAt.UTC(), boosterList[0].CompletedAt.UTC())
	})
}
