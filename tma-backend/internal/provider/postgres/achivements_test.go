package postgres_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/achievements"

	"fibarium/go-kit/utils"

	"github.com/google/uuid"
	jsoniter "github.com/json-iterator/go"
)

func createAchievement(achType domain.AchievementType, points domain.Points) achievements.Achievement {
	if points == 0 {
		points = domain.Points(rand.Uint32N(100) + 1)
	}
	return achievements.Achievement{
		Description: utils.Ptr(uuid.NewString()),
		BannerURL:   utils.Ptr(uuid.NewString()),
		Name:        uuid.NewString(),
		LogoURL:     uuid.NewString(),
		PropData:    jsoniter.RawMessage(`{"count":5}`),
		Type:        achType,
		Points:      points,
		IsActive:    true,
	}
}

func (s *TestSuite) TestGetAchievementByType() {
	s.Run("test GetAchievementByType: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate achievements cascade")
		s.NoError(err)

		achList := []achievements.Achievement{createAchievement(domain.AchievementTypeFirstGuild, 0)}
		err = s.repo.CreateAchievementList(ctx, achList...)
		s.NoError(err)
		ach := achList[0]

		item, err := s.repo.GetAchievementByType(ctx, ach.Type)
		s.NoError(err)
		s.Equal(ach.ID, item.ID)
		s.Equal(ach.Type, item.AchievementType)
		s.Equal(ach.Points, item.Points)
		s.Equal(ach.Name, item.Name)
		s.Equal(ach.LogoURL, item.LogoURL)
		s.Equal(ach.Description, item.Description)
		s.Equal(ach.BannerURL, item.BannerURL)
		s.Equal(ach.IsActive, item.IsActive)
	})

	s.Run("test GetAchievementByType: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetAchievementByType(ctx, 999999)
		s.Error(err)
		s.ErrorIs(err, domain.ErrEntityNotFound)
	})
}

func (s *TestSuite) TestCreateAchievementForUser() {
	s.Run("test CreateAchievementForUser: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate user_achievements cascade")
		s.NoError(err)

		_, err = s.repo.GetConnection().Exec(ctx, "truncate achievements cascade")
		s.NoError(err)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		achList := []achievements.Achievement{createAchievement(domain.AchievementTypeFirstGuild, 0)}
		err = s.repo.CreateAchievementList(ctx, achList...)
		s.NoError(err)
		s.True(achList[0].ID > 0)

		points := domain.Points(rand.Uint32N(100) + 1)
		err = s.repo.CreateAchievementForUser(ctx, achList[0].ID, userID, points)
		s.NoError(err)

		status, err := s.repo.CheckUserAchievementStatus(ctx, userID, achList[0].ID)
		s.NoError(err)
		s.True(status.Exist)
		s.Equal(points, status.Points)
	})

	s.Run("test CheckUserAchievementExist: negative case", func() {
		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(context.Background(), req)
		s.NoError(err)
		s.True(userID > 0)

		status, err := s.repo.CheckUserAchievementStatus(context.Background(), userID, 999)
		s.NoError(err)
		s.False(status.Exist)
		s.Empty(status.Points)
	})
}

func (s *TestSuite) TestGetAchievementListForUser() {
	s.Run("test GetAchievementListForUser: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate user_achievements cascade")
		s.NoError(err)

		_, err = s.repo.GetConnection().Exec(ctx, "truncate achievements cascade")
		s.NoError(err)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		achList := []achievements.Achievement{ // sort asc
			createAchievement(domain.AchievementTypeFirstGuild, 1), // bind to user
			createAchievement(domain.AchievementTypeTenGuilds, 2),  // just exist
		}
		err = s.repo.CreateAchievementList(ctx, achList...)
		s.NoError(err)
		for i := range achList {
			s.True(achList[i].ID > 0)
		}

		err = s.repo.CreateAchievementForUser(ctx, achList[0].ID, userID, domain.Points(rand.Uint32N(100)+1))
		s.NoError(err)

		err = s.repo.UpdateAchievementClaimed(ctx, userID, achList[0].ID, achList[0].Points)
		s.NoError(err)

		items, err := s.repo.GetAchievementListForUser(ctx, userID, 100)
		s.NoError(err)
		s.NotEmpty(items)

		for i := range items {
			if items[i].AchievementType == domain.AchievementTypeFirstGuild {
				s.True(items[i].IsClaimed)
				s.Equal(userID, items[i].UserID)
			} else {
				s.False(items[i].IsClaimed)
				s.Empty(items[i].UserID)
			}

			s.Equal(achList[i].Name, items[i].Name)
			s.Equal(achList[i].Description, items[i].Description)
			s.Equal(achList[i].Points, items[i].Points)
			s.Equal(achList[i].LogoURL, items[i].LogoURL)
		}
	})

	s.Run("test CheckUserAchievementExist: negative case", func() {
		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(context.Background(), req)
		s.NoError(err)
		s.True(userID > 0)

		status, err := s.repo.CheckUserAchievementStatus(context.Background(), userID, 999)
		s.NoError(err)
		s.False(status.Exist)
		s.Empty(status.Points)
	})
}
