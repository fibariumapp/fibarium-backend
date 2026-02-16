package postgres_chats //nolint:revive,stylecheck

import (
	"context"
	"database/sql"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/guilds"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

var guildAccessListStatus = []domain.GuildAccessStatus{
	domain.GuildAccessStatusReady,
	domain.GuildAccessStatusAccepted,
}

func (r *Repo) HasAccessInGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID) (bool, error) {
	var status domain.GuildAccessStatus
	var isPremium bool
	err := r.db.QueryRow(ctx,
		`select status, is_premium from tg_private_chat_access where telegram_id = $1 and chat_id = $2 order by created_at desc limit 1`,
		telegramID, chatID).Scan(&status, &isPremium)
	switch {
	default:
		return false, err
	case errors.Is(err, pgx.ErrNoRows):
		return false, nil
	case err == nil:
	}

	if status == domain.GuildAccessStatusBanned {
		return false, nil
	}

	if status == domain.GuildAccessStatusReady || status == domain.GuildAccessStatusAccepted {
		return true, nil
	}

	if isPremium {
		return true, nil
	}

	return false, nil
}

func (r *Repo) BatchUpdateGuildAccessStatus(ctx context.Context, items ...domain.GuildAccess) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			r.logger.Info("BatchUpdateGuildAccessStatus: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	const query = `
		insert into tg_private_chat_access(telegram_id, chat_id, status) values ($1, $2, $3)
		on conflict (chat_id, telegram_id) do update set status = $3, updated_at = now() at time zone 'UTC'`

	const queryGuildHistory = `insert into ts_tg_private_chat_history(telegram_id, chat_id, status, points) values ($1, $2, $3, $4)`

	batch := &pgx.Batch{}
	for _, item := range items {
		batch.Queue(query, item.TelegramID, item.ChatID, item.Status)
		batch.Queue(queryGuildHistory, item.TelegramID, item.ChatID, item.Status, item.Points)
	}

	br := tx.SendBatch(ctx, batch)

	for i := 0; i < 2*len(items); i++ {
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

func (r *Repo) CreateChatList(ctx context.Context, items ...guilds.Guild) error {
	const query = `
		insert into tg_private_chats(name, description, short_info, whitelist, external_id, chat_id, prop_data, status, logo_url, bot_admin_id, points, moderators) values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		on conflict (chat_id) do update set name = $1, description = $2, short_info = $3, whitelist = $4, chat_id = $6, prop_data = $7, status = $8, logo_url = $9, bot_admin_id = $10, points = $11, moderators = $12
	`

	const queryChatAccess = `
		insert into tg_private_chat_access(telegram_id, chat_id, status) values ($1, $2, $3)
		on conflict (telegram_id, chat_id) do nothing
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

	for _, d := range items {
		_, err = tx.Exec(ctx, query,
			d.Name, d.Description, d.ShortInfo, d.Whitelist,
			d.UUID, d.ChatID, d.PropData, d.Status,
			d.LogoURL, d.BotAdminID, d.Points, d.Moderators,
		)
		if err != nil {
			return err
		}

		if len(d.Whitelist) > 0 {
			for _, telegramID := range d.Whitelist {
				_, err = tx.Exec(ctx, queryChatAccess, telegramID, d.ChatID, domain.GuildAccessStatusReady)
				if err != nil {
					return err
				}
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetGuildUsersCount(ctx context.Context, guildID domain.ChatID) (uint32, error) {
	var count uint32
	err := r.db.QueryRow(
		ctx, `select count(*) from tg_private_chat_access where chat_id = $1 and status = $2`, guildID, domain.GuildAccessStatusAccepted,
	).Scan(&count)
	return count, err
}

func (r *Repo) GetUserGuildsCount(ctx context.Context, telegramID domain.TelegramID) (uint32, error) {
	var count uint32
	err := r.db.QueryRow(
		ctx, `select count(*) from tg_private_chat_access where telegram_id = $1 and status = $2`, telegramID, domain.GuildAccessStatusAccepted,
	).Scan(&count)
	return count, err
}

func (r *Repo) GetUsersFromGuild(ctx context.Context, guildID domain.ChatID, count uint32) ([]domain.TelegramID, error) {
	rows, err := r.db.Query(ctx,
		`select telegram_id from tg_private_chat_access where chat_id = $1 and status = $2 order by created_at desc limit $3`,
		guildID, domain.GuildAccessStatusAccepted, count,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.TelegramID
	for rows.Next() {
		var entity domain.TelegramID
		err = rows.Scan(&entity)
		if err != nil {
			return nil, err
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) GetGuildListForUser(ctx context.Context, telegramID domain.TelegramID) ([]domain.GuildForUser, error) {
	rows, err := r.db.Query(ctx,
		`
	select guild.external_id, guild.name, guild.description, guild.short_info,
	guild.invite_link, guild.chat_id, guild.logo_url, guild.points, tpca.status
	from tg_private_chats as guild
	left join public.tg_private_chat_access tpca on tpca.telegram_id = $1 and tpca.chat_id = guild.chat_id
	where guild.status=$2 and (tpca.status is null or tpca.status = any($3))
	order by guild.created_at
`,
		telegramID, domain.GuildStatusActive, guildAccessListStatus,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.GuildForUser
	for rows.Next() {
		var entity domain.GuildForUser
		var status *domain.GuildAccessStatus
		var description, shortInfo, inviteLink, logoURL sql.NullString
		err = rows.Scan(
			&entity.ID, &entity.Name, &description, &shortInfo,
			&inviteLink, &entity.ChatID, &logoURL, &entity.Points, &status)
		if err != nil {
			return nil, err
		}

		if status != nil {
			entity.GuildAccessStatus = *status
		} else {
			entity.GuildAccessStatus = domain.GuildAccessStatusUnspecified // GuildAccessStatusForbidden
			// entity.InviteLink = nil
		}

		if entity.GuildAccessStatus == domain.GuildAccessStatusBanned {
			continue
		}

		if description.Valid {
			entity.Description = &description.String
		}

		if shortInfo.Valid {
			entity.ShortInfo = &shortInfo.String
		}

		if inviteLink.Valid {
			entity.InviteLink = &inviteLink.String
		}

		if logoURL.Valid {
			entity.LogoURL = &logoURL.String
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) GetGuildByExternalID(ctx context.Context, telegramID domain.TelegramID, externalID domain.GuildID) (domain.GuildForUser, error) {
	var entity domain.GuildForUser
	var status *domain.GuildAccessStatus

	err := r.db.QueryRow(ctx,
		`
	select guild.external_id, guild.name, guild.description, 
	guild.short_info, guild.invite_link, guild.chat_id, guild.logo_url, guild.points, tpca.status
	from tg_private_chats as guild
	left join public.tg_private_chat_access tpca on tpca.telegram_id = $1 and tpca.chat_id = guild.chat_id
	where guild.external_id = $2 and guild.status=$3 and (tpca.status is null or tpca.status = any($4))`,
		telegramID, externalID, domain.GuildStatusActive, guildAccessListStatus,
	).Scan(
		&entity.ID, &entity.Name, &entity.Description, &entity.ShortInfo,
		&entity.InviteLink, &entity.ChatID, &entity.LogoURL, &entity.Points, &status,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	if status != nil {
		entity.GuildAccessStatus = *status
	} else {
		entity.GuildAccessStatus = domain.GuildAccessStatusUnspecified
	}

	if entity.GuildAccessStatus == domain.GuildAccessStatusBanned {
		return entity, domain.ErrEntityNotFound
	}

	return entity, nil
}

func (r *Repo) GetGuildMembers(ctx context.Context, chatID domain.ChatID, limit int) ([]domain.GuildMember, error) {
	rows, err := r.db.Query(ctx, `
		select telegram_id from tg_private_chat_access
		where chat_id = $1 and status = $2 order by id desc limit $3`, chatID, domain.GuildAccessStatusAccepted, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.GuildMember
	for rows.Next() {
		var entity domain.GuildMember
		err = rows.Scan(&entity.TelegramID)
		if err != nil {
			return nil, err
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) GetGuildList(ctx context.Context, filter domain.GetGuildListFilter) ([]domain.Guild, error) {
	columns := []string{
		"id", "external_id", "name", "bot_admin_id",
		"description", "short_info", "invite_link", "moderators",
		"chat_id", "logo_url", "status", "prop_data", "points",
	}
	q := squirrel.Select(columns...).
		From("tg_private_chats").
		OrderBy("id desc").
		PlaceholderFormat(squirrel.Dollar)

	if filter.BotAdminID > 0 {
		q = q.Where("bot_admin_id = ?", filter.BotAdminID)
	}

	if filter.ModeratorID > 0 {
		q = q.Where("? = ANY(moderators)", filter.ModeratorID)
	}

	if filter.Status > 0 {
		q = q.Where("status = ?", filter.Status)
	}

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.Guild
	for rows.Next() {
		var entity domain.Guild
		var description, shortInfo, inviteLink, logoURL sql.NullString
		err = rows.Scan(
			&entity.ID, &entity.ExternalID, &entity.Name, &entity.BotAdminID,
			&description, &shortInfo, &inviteLink, &entity.Moderators,
			&entity.ChatID, &logoURL, &entity.Status,
			&entity.PropData, &entity.Points,
		)
		if err != nil {
			return nil, err
		}

		if description.Valid {
			entity.Description = description.String
		}

		if shortInfo.Valid {
			entity.ShortInfo = shortInfo.String
		}

		if inviteLink.Valid {
			entity.InviteLink = &inviteLink.String
		}

		if logoURL.Valid {
			entity.LogoURL = logoURL.String
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) GetGuildByChatID(ctx context.Context, id domain.ChatID) (domain.Guild, error) {
	columns := []string{
		"id", "external_id", "name", "bot_admin_id",
		"description", "short_info", "invite_link", "moderators",
		"chat_id", "logo_url", "status", "prop_data", "points",
	}
	q := squirrel.Select(columns...).
		From("tg_private_chats").
		PlaceholderFormat(squirrel.Dollar)

	q = q.Where("chat_id = ?", id)

	query, args, err := q.ToSql()
	if err != nil {
		return domain.Guild{}, err
	}

	var entity domain.Guild
	var description, shortInfo, inviteLink, logoURL sql.NullString
	err = r.db.QueryRow(ctx, query, args...).Scan(
		&entity.ID, &entity.ExternalID, &entity.Name, &entity.BotAdminID,
		&description, &shortInfo, &inviteLink, &entity.Moderators,
		&entity.ChatID, &logoURL, &entity.Status, &entity.PropData, &entity.Points,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	if description.Valid {
		entity.Description = description.String
	}

	if shortInfo.Valid {
		entity.ShortInfo = shortInfo.String
	}

	if inviteLink.Valid {
		entity.InviteLink = &inviteLink.String
	}

	if logoURL.Valid {
		entity.LogoURL = logoURL.String
	}

	return entity, nil
}

func (r *Repo) UpdateGuild(ctx context.Context, req domain.UpdateGuildRequest) error {
	_, err := r.db.Exec(ctx, `update tg_private_chats set invite_link = $1, updated_at = now() at time zone 'UTC' where chat_id = $2`, req.InviteLink, req.ChatID)
	return err
}

func (r *Repo) HasRewardFromGuild(ctx context.Context, telegramID domain.TelegramID, chatID domain.ChatID) (bool, error) {
	var result bool
	err := r.db.QueryRow(ctx,
		`select true from ts_tg_private_chat_history
		where telegram_id = $1 and chat_id = $2 and points is not null limit 1`, telegramID, chatID).Scan(&result)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	return result, nil
}

func (r *Repo) GetUserGuilds(ctx context.Context, telegramID domain.TelegramID, filter domain.GetUserGuildsFilter) ([]domain.GuildForUser, error) {
	columns := []string{"chat_id", "status"}
	q := squirrel.Select(columns...).
		From("tg_private_chat_access").
		OrderBy("id desc").
		PlaceholderFormat(squirrel.Dollar)

	if filter.Status > 0 {
		q = q.Where("status = ?", filter.Status)
	}

	q = q.Where("telegram_id = ?", telegramID)

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.GuildForUser
	for rows.Next() {
		var entity domain.GuildForUser
		err = rows.Scan(&entity.ChatID, &entity.GuildAccessStatus)
		if err != nil {
			return nil, err
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}
