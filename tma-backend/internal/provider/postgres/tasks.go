package postgres

import (
	"context"
	"database/sql"
	"time"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (r *Repo) GetActivitiesForUser(ctx context.Context, taskCategory domain.TaskCategory, userID domain.UserID) ([]domain.Task, error) {
	const query = `
		select
		    task.id, task.name, task.points, task.logo_urls, task.type, task.prop_data, 
		    task.short_info, task.prop_id, task.description, user_task.id,
			case when user_task.id is not null then true else false end as completed,
			case when parent_user_task.id is not null then true else false end as parent_completed
		from properties as task
		left join user_properties as user_task on user_task.prop_id = task.id and user_task.user_id = $1 and user_task.is_claimed = true
		left join user_properties as parent_user_task on task.prop_id is not null and parent_user_task.prop_id = task.prop_id and parent_user_task.user_id = $2 and parent_user_task.is_claimed = true
		where task.is_active = true and task.category = $3 and task.is_tma = true
		order by completed, task.priority, task.created_at desc limit 100
	`

	rows, err := r.db.Query(ctx, query, userID, userID, taskCategory)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var propData []byte
	var userPropertyID sql.Null[uint32]
	var entities []domain.Task
	for rows.Next() {
		var entity domain.Task
		var shortInfo, description sql.NullString
		err = rows.Scan(
			&entity.ID, &entity.Name, &entity.Points, &entity.LogoURLs,
			&entity.PropertyType, &propData, &shortInfo, &entity.ParentPropertyID,
			&description, &userPropertyID, &entity.Completed, &entity.ParentCompleted,
		)
		if err != nil {
			return nil, err
		}

		err = entity.UnmarshalJSON(propData)
		if err != nil {
			return nil, err
		}

		entity.UserPropertyID = userPropertyID.V
		if shortInfo.Valid {
			entity.ShortInfo = &shortInfo.String
		}

		if description.Valid {
			entity.Description = &description.String
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) CreateUserProperty(ctx context.Context, req domain.CreateRepoUserPropertyReq) error {
	if req.Points <= 0 {
		return domain.ErrInvalidTaskPoints
	}

	var err error
	tx := req.WithTx
	if tx == nil {
		tx, err = r.db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	const query = `update users set balance_points = balance_points + $1, total_points = total_points + $2, updated_at = now() at time zone 'utc' where id = $3`
	_, err = tx.Exec(ctx, query, req.Points, req.Points, req.UserID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `insert into user_properties(user_id, prop_id, prop_data, is_claimed) values ($1, $2, $3, true) returning id`, req.UserID, req.PropertyID, req.Data)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `insert into user_points_history(user_id, prop_id, points) values ($1, $2, $3)`,
		req.UserID, req.PropertyID, req.Points,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
		req.UserID, req.PropertyID, domain.UserBalanceHistoryTypeTask, req.Points, domain.CurrencyTypePoints, true,
	)

	return tx.Commit(ctx)
}

func (r *Repo) GetPropertyByID(ctx context.Context, propertyID uint32) (*domain.Task, error) {
	const query = `select name, points, type, prop_data, is_active from properties where id = $1 limit 1`

	var data []byte
	entity := domain.Task{ID: propertyID}
	err := r.db.QueryRow(ctx, query, propertyID).Scan(
		&entity.Name, &entity.Points, &entity.PropertyType, &data, &entity.IsActive,
	)
	switch {
	default:
		return nil, err
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrEntityNotFound
	case err == nil:
	}

	err = entity.UnmarshalJSON(data)
	if err != nil {
		return nil, err
	}

	return &entity, nil
}

func (r *Repo) GetUserPropertyByFilterWallet(ctx context.Context, req domain.WalletProperty) (domain.UserTask, error) {
	jsonb, err := json.Marshal(req)
	if err != nil {
		return domain.UserTask{}, err
	}
	return r.fetchUserPropertyByFilter(ctx, jsonb)
}

func (r *Repo) GetUserPropertyByFilterWeb(ctx context.Context, req domain.WebProperty) (domain.UserTask, error) {
	jsonb, err := json.Marshal(req)
	if err != nil {
		return domain.UserTask{}, err
	}
	return r.fetchUserPropertyByFilter(ctx, jsonb)
}

func (r *Repo) GetUserPropertyByFilterReferralClaim(ctx context.Context, req domain.ReferralClaimProperty) (domain.UserTask, error) {
	jsonb, err := json.Marshal(req)
	if err != nil {
		return domain.UserTask{}, err
	}
	return r.fetchUserPropertyByFilter(ctx, jsonb)
}

func (r *Repo) fetchUserPropertyByFilter(ctx context.Context, search []byte) (domain.UserTask, error) {
	const query = `select id, user_id, prop_id from user_properties where prop_data @> $1::jsonb limit 1`

	entity := domain.UserTask{}
	err := r.db.QueryRow(ctx, query, search).Scan(&entity.ID, &entity.TaskID, &entity.UserID)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) GetPropertyByType(ctx context.Context, propertyType domain.PropertyType) (domain.Task, error) {
	const query = `select id, points, is_one_time from properties where type = $1 and is_active = true limit 1`

	entity := domain.Task{PropertyType: propertyType}
	err := r.db.QueryRow(ctx, query, propertyType).Scan(&entity.ID, &entity.Points, &entity.IsOneTime)
	switch {
	default:
		return domain.Task{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Task{}, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) CreateDailyTaskForUser(ctx context.Context, propertyType domain.PropertyType, userID domain.UserID) (domain.BindTask, error) {
	task, err := r.GetPropertyByType(ctx, propertyType)
	switch {
	default:
		return domain.BindTask{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.BindTask{}, domain.ErrEntityNotFound
	case err == nil:
	}

	if task.IsOneTime {
		return domain.BindTask{}, nil
	}

	userDailyTask := domain.BindTask{}
	var nextBonusAfter time.Time
	err = r.db.QueryRow(ctx, `select id, next_bonus_after from user_properties_daily_tasks where prop_id = $1 and user_id = $2 order by id desc limit 1`, task.ID, userID).Scan(&userDailyTask.ID, &nextBonusAfter)
	switch {
	default:
		return domain.BindTask{}, err
	case errors.Is(err, pgx.ErrNoRows):
	case err == nil:
	}

	if time.Now().UTC().Before(nextBonusAfter) {
		return domain.BindTask{}, nil
	}

	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return domain.BindTask{}, err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.BindTask{}, nil
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	err = tx.QueryRow(ctx, `insert into user_properties_daily_tasks (user_id, prop_id, next_bonus_after) values ($1, $2, $3) returning id`, userID, task.ID, time.Now().UTC().Add(24*time.Hour).Truncate(24*time.Hour)).Scan(&userDailyTask.ID) //nolint:mnd
	if err != nil {
		return domain.BindTask{}, nil
	}

	_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, task.Points, task.Points, userID)
	if err != nil {
		return domain.BindTask{}, nil
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, task.Points, task.Points)
	if err != nil {
		return domain.BindTask{}, err
	}

	_, err = tx.Exec(ctx, `insert into user_points_history(user_id, prop_daily_id, points) values ($1, $2, $3)`,
		userID, task.ID, task.Points,
	)

	_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
		userID, task.ID, domain.UserBalanceHistoryTypeTask, task.Points, domain.CurrencyTypePoints, true,
	)

	err = tx.Commit(ctx)
	if err != nil {
		return domain.BindTask{}, nil
	}

	return domain.BindTask{
		ID:     userDailyTask.ID,
		Points: task.Points,
	}, nil
}

func (r *Repo) CreateTaskForUser(ctx context.Context, propertyType domain.PropertyType, userID domain.UserID) (domain.BindTask, error) {
	task, err := r.GetPropertyByType(ctx, propertyType)
	switch {
	default:
		return domain.BindTask{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.BindTask{}, domain.ErrEntityNotFound
	case err == nil:
	}

	if !task.IsOneTime {
		return domain.BindTask{}, nil
	}

	userTask := domain.BindTask{}
	err = r.db.QueryRow(ctx, `select id from user_properties where prop_id = $1 and user_id = $2 order by id desc limit 1`, task.ID, userID).Scan(&userTask.ID)
	switch {
	default:
		return domain.BindTask{}, err
	case errors.Is(err, pgx.ErrNoRows):
	case err == nil:
	}

	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return domain.BindTask{}, err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.BindTask{}, nil
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	err = tx.QueryRow(ctx, `insert into user_properties (user_id, prop_id, is_claimed) values ($1, $2, true) returning id`, userID, task.ID).Scan(&userTask.ID)
	if err != nil {
		return domain.BindTask{}, nil
	}

	_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, task.Points, task.Points, userID)
	if err != nil {
		return domain.BindTask{}, nil
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, task.Points, task.Points)
	if err != nil {
		return domain.BindTask{}, err
	}

	_, err = tx.Exec(ctx, `insert into user_points_history(user_id, prop_id, points) values ($1, $2, $3)`,
		userID, task.ID, task.Points,
	)

	_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
		userID, task.ID, domain.UserBalanceHistoryTypeTask, task.Points, domain.CurrencyTypePoints, true,
	)

	err = tx.Commit(ctx)
	if err != nil {
		return domain.BindTask{}, nil
	}

	return domain.BindTask{
		ID:     userTask.ID,
		Points: task.Points,
	}, nil
}

func (r *Repo) GetUserTaskState(ctx context.Context, taskID uint32, userID domain.UserID) (domain.UserTaskState, error) {
	item := domain.UserTaskState{}
	err := r.db.QueryRow(ctx,
		`select id, is_claimed from user_properties where prop_id = $1 and user_id = $2 limit 1`,
		taskID, userID).Scan(&item.ID, &item.IsClaimed)
	switch {
	default:
		return item, err
	case errors.Is(err, pgx.ErrNoRows):
		return item, domain.ErrEntityNotFound
	case err == nil:
	}

	return item, nil
}

func (r *Repo) GetPropertyByOnchainActionTask(ctx context.Context, req domain.OnchainActionTask) (*domain.Task, error) {
	jsonb, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	return r.fetchPropertyByFilter(ctx, jsonb)
}

func (r *Repo) fetchPropertyByFilter(ctx context.Context, search []byte) (*domain.Task, error) {
	const query = `select id, points from properties where prop_data @> $1::jsonb limit 1`

	entity := &domain.Task{}
	err := r.db.QueryRow(ctx, query, search).Scan(&entity.ID, &entity.Points)
	switch {
	default:
		return nil, err
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}
