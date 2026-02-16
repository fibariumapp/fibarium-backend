package postgres_chats //nolint:revive,stylecheck

import (
	"context"
	"database/sql"
	"errors"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (r *Repo) CreatePoll(ctx context.Context, req domain.CreatePollRequest) error {
	const query = `
		insert into
 			tg_guild_polls(poll_id, chat_id, question, explanation, options, correct_index, points, bot_admin_id, deadline_at, status)
 		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
 		on conflict (poll_id) do nothing
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	_, err = tx.Exec(ctx, query,
		req.ID, req.ChatID, req.Question, req.Explanation,
		req.Options, req.CorrectOptionID, req.Points, req.BotAdminID, req.DeadlineAt, domain.PollStatusActive,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetPollByID(ctx context.Context, id domain.PollID) (domain.Poll, error) {
	var entity domain.Poll
	const query = `select poll_id, chat_id, question, options, correct_index, points, bot_admin_id, status, deadline_at, explanation from tg_guild_polls where poll_id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entity.PollID, &entity.ChatID, &entity.Question, &entity.Options, &entity.CorrectOptionID,
		&entity.Points, &entity.BotAdminID, &entity.Status, &entity.DeadlineAt, &entity.Explanation,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (r *Repo) GetPollWinners(ctx context.Context, id domain.PollID) (domain.PollUserWinnerResult, error) {
	var result domain.PollUserWinnerResult

	rows, err := r.db.Query(ctx, `
		select telegram_id from ts_guild_poll_history where poll_id = $1 and is_correct = true`, id)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	var entities []domain.TelegramID
	for rows.Next() {
		var entity domain.TelegramID
		err = rows.Scan(&entity)
		if err != nil {
			return result, err
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return result, err
	}

	result.PollID = id
	result.List = entities

	return result, nil
}

func (r *Repo) BatchInsertPollUserAnswer(ctx context.Context, items ...domain.PollUserAnswer) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			r.logger.Info("BatchInsertPollUserAnswer: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	const query = `insert into ts_guild_poll_history(poll_id, telegram_id, is_correct) values ($1, $2, $3)`

	batch := &pgx.Batch{}
	for _, item := range items {
		batch.Queue(query, item.PollID, item.TelegramID, item.IsCorrect)
	}

	br := tx.SendBatch(ctx, batch)

	for i := 0; i < batch.Len(); i++ {
		if _, err = br.Exec(); err != nil {
			_ = br.Close()
			return err
		}
	}

	if err = br.Close(); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repo) UpdatePollStatus(ctx context.Context, id domain.PollID, status domain.PollStatus) error {
	_, err := r.db.Exec(ctx, `update tg_guild_polls set status = $1 where poll_id = $2`, status, id)
	return err
}

func (r *Repo) GetPollDeadlined(ctx context.Context) ([]domain.PollShort, error) {
	const query = `
		select poll_id, chat_id, points from tg_guild_polls where status = $1 and now() at time zone 'UTC' > deadline_at order by id
	`

	rows, err := r.GetConnection().Query(ctx, query, domain.PollStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.PollShort
	for rows.Next() {
		var item domain.PollShort
		err = rows.Scan(&item.PollID, &item.ChatID, &item.Points)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return items, nil
}
