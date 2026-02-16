package postgres_test

import (
	"context"
	"time"

	"tma-backend/internal/domain"
)

func (s *TestSuite) TestCreateUserWithWallet() {
	s.Run("test CreateUserWithProperty: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate users cascade")
		s.NoError(err)

		size := 50
		var users []domain.TelegramUser
		for i := 0; i < size; i++ {
			req := createTelegramUserRequest()
			id, err := s.repo.CreateTelegramUser(ctx, req)
			s.NoError(err)
			s.True(id > 0)

			points := domain.Points(i + 1)
			_, err = s.repo.GetConnection().Exec(ctx, `update users set total_points = $1 where id = $2`, points, id)
			s.NoError(err)

			user := domain.TelegramUser{ID: id, TotalPoints: points}
			users = append(users, user)
		}

		items, err := s.repo.GetTgLeaderboard(ctx, 10)
		s.NoError(err)
		s.True(len(items) > 0)
		for i, value := range items {
			s.Equalf(users[len(users)-1-i].ID, value.ID, "item %d expected %d got %d", i, users[len(users)-1-i].ID, value.ID)
			s.Equal(users[len(users)-1-i].TotalPoints, value.TotalPoints, "item %d expected %d got %d", i, users[len(users)-1-i].TotalPoints, value.TotalPoints)
		}
	})
}

func (s *TestSuite) TestGetTgUserRank() {
	s.Run("test GetTgUserRank: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate users cascade")
		s.NoError(err)

		size := 50
		var userRankID1, userRankID2 domain.UserID
		for i := 0; i < size; i++ {
			req := createTelegramUserRequest()
			id, err := s.repo.CreateTelegramUser(ctx, req)
			s.NoError(err)
			s.True(id > 0)
			if userRankID1 == 0 {
				userRankID1 = id
				userRankID2 = id + 1
			}

			points := domain.Points(i + 1)
			_, err = s.repo.GetConnection().Exec(ctx, `update users set total_points = $1 where id = $2`, points, id)
			s.NoError(err)
		}

		userRank, err := s.repo.GetTgUserRank(ctx, userRankID1)
		s.NoError(err)
		s.True(userRank.ID > 0)

		userRank2, err := s.repo.GetTgUserRank(ctx, userRankID2)
		s.NoError(err)
		s.True(userRank2.ID > 0)

		s.True(userRank.Rank > userRank2.Rank) // выше ранг хуже
		s.True(userRank.TotalPoints < userRank2.TotalPoints)
	})
}
