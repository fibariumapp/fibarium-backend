package postgres_chats_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"

	"github.com/google/uuid"
)

func createPoll() domain.CreatePollRequest {
	options := []string{uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()}
	resp := domain.CreatePollRequest{
		ID:              domain.PollID(uuid.NewString()),
		ChatID:          domain.ChatID(rand.Int64()),
		Question:        uuid.NewString(),
		Options:         options,
		Points:          domain.Points(rand.IntN(1000) + 1),
		CorrectOptionID: int(rand.Int64N(int64(len(options)))),
		BotAdminID:      rand.Int64(),
		Explanation:     uuid.NewString(),
		DeadlineAt:      time.Now().Add(time.Hour),
	}
	return resp
}

func createPollUserAnswer(pollID domain.PollID, isCorrect bool) domain.PollUserAnswer {
	return domain.PollUserAnswer{
		PollID:     pollID,
		TelegramID: domain.TelegramID(rand.Int64()),
		IsCorrect:  isCorrect,
	}
}

func (s *TestSuite) TestCreatePoll() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful create poll", func() {
		poll := createPoll()
		err := s.repo.CreatePoll(ctx, poll)
		s.NoError(err)

		result, err := s.repo.GetPollByID(ctx, poll.ID)
		s.NoError(err)
		s.Equal(poll.Points, result.Points)
		s.Equal(poll.BotAdminID, result.BotAdminID)
		s.Equal(poll.ChatID, result.ChatID)
		s.Equal(poll.Explanation, result.Explanation)
		s.Equal(poll.CorrectOptionID, int(result.CorrectOptionID))
		s.Equal(poll.Options, result.Options)
		s.Equal(poll.Question, result.Question)
		s.True(poll.DeadlineAt.Equal(result.DeadlineAt))
		s.Equal(domain.PollStatusActive, result.Status)
	})

	s.Run("failure create duplicate poll", func() {
		poll := createPoll()
		err := s.repo.CreatePoll(ctx, poll)
		s.NoError(err)

		err = s.repo.CreatePoll(ctx, poll)
		s.NoError(err)
	})
}

func (s *TestSuite) TestGetPollWinners() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful get winners from poll", func() {
		poll := createPoll()
		err := s.repo.CreatePoll(ctx, poll)
		s.NoError(err)

		var items []domain.PollUserAnswer
		winnersCount := 100
		for range winnersCount {
			items = append(items, createPollUserAnswer(poll.ID, true))
		}

		for range rand.Int64N(100) + 1 {
			items = append(items, createPollUserAnswer(poll.ID, false))
		}

		err = s.repo.BatchInsertPollUserAnswer(ctx, items...)
		s.NoError(err)

		winners := items[:winnersCount-1]
		result, err := s.repo.GetPollWinners(ctx, poll.ID)
		s.NoError(err)
		s.Len(result.List, winnersCount)
		s.Equal(poll.ID, result.PollID)

		for i := range winners {
			s.Equal(winners[i].TelegramID, result.List[i])
		}
	})
}

func (s *TestSuite) TestUpdatePollStatus() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful update status poll", func() {
		poll := createPoll()
		err := s.repo.CreatePoll(ctx, poll)
		s.NoError(err)

		err = s.repo.UpdatePollStatus(ctx, poll.ID, domain.PollStatusCompleted)
		s.NoError(err)

		result, err := s.repo.GetPollByID(ctx, poll.ID)
		s.NoError(err)
		s.Equal(poll.Points, result.Points)
		s.Equal(poll.BotAdminID, result.BotAdminID)
		s.Equal(poll.ChatID, result.ChatID)
		s.Equal(poll.Explanation, result.Explanation)
		s.Equal(poll.CorrectOptionID, int(result.CorrectOptionID))
		s.Equal(poll.Options, result.Options)
		s.Equal(poll.Question, result.Question)
		s.True(poll.DeadlineAt.Equal(result.DeadlineAt))
		s.Equal(domain.PollStatusCompleted, result.Status)
	})
}

func (s *TestSuite) TestGetPollDeadlined() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	s.Run("successful update status poll", func() {
		poll := createPoll()
		err := s.repo.CreatePoll(ctx, poll)
		s.NoError(err)

		deadlinedAt := time.Now().Add(-1 * time.Hour)
		_, err = s.pgPool.Exec(ctx, `update tg_guild_polls set deadline_at = $1 where poll_id = $2`, deadlinedAt, poll.ID)
		s.NoError(err)

		result, err := s.repo.GetPollDeadlined(ctx)
		s.NoError(err)
		s.NotEmpty(result)
		s.Equal(poll.ID, result[0].PollID)
		s.Equal(poll.Points, result[0].Points)
	})
}
