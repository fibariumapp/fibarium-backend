-- +goose Up
-- +goose StatementBegin

create schema if not exists public;

create table if not exists tg_private_chats
(
    id           integer generated always as identity primary key,
    external_id  uuid        not null,
    chat_id      bigint      not null,
    name         text        not null,
    description  text                 default null,
    short_info   text                 default null,
    logo_url     text                 default null,
    invite_link  text                 default null,
    prop_data    jsonb                default null,
    whitelist    bigint[],
    moderators   bigint[],
    points       integer     not null default 0,
    bot_admin_id bigint               default 0, -- guild admin telegram id
    status       integer     not null default 0, -- 0 - disable, 1 - active
    creator      jsonb                default null,
    created_at   timestamptz not null default (now() at time zone 'UTC'),
    updated_at   timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists tg_private_chats_unique_idx on tg_private_chats using btree (chat_id);
create index if not exists tg_private_chats_uuid_idx on tg_private_chats using btree (external_id);
create index if not exists tg_private_chats_bot_admin_id_idx on tg_private_chats using btree (bot_admin_id);
alter table tg_private_chats
    add constraint tg_private_chats_name_length_ck check (char_length(name) > 0);
alter table tg_private_chats
    add constraint tg_private_chats_bot_admin_id_ck check (bot_admin_id > 0);

create table if not exists tg_private_chat_access
(
    id          bigint generated always as identity primary key,
    telegram_id bigint      not null,
    chat_id     bigint      not null,
    status      integer     not null default 0,     -- 0 - disable, 1 - active
    is_premium  boolean              default false, -- user can go in / out any time without any restriction
    created_at  timestamptz not null default (now() at time zone 'utc'),
    updated_at  timestamptz not null default (now() at time zone 'utc')
);
create unique index if not exists tg_private_chat_access_unique_idx on tg_private_chat_access (chat_id, telegram_id);

create table if not exists ts_tg_private_chat_history
(
    chat_id     bigint      not null,
    telegram_id bigint      not null,
    status      integer     not null default 0,
    points      integer              default null,
    timestamp   timestamptz not null default (now() at time zone 'UTC')
);
select create_hypertable('ts_tg_private_chat_history', 'timestamp',
                         if_not_exists => true, chunk_time_interval => interval '7 days');
create index if not exists ts_tg_private_chat_history_idx on ts_tg_private_chat_history (telegram_id, timestamp desc);

create table if not exists tg_private_chat_user_artefacts
(
    id          bigint generated always as identity primary key,
    telegram_id bigint      not null,
    chat_id     bigint      not null,
    prop_data   jsonb                default null,
    created_at  timestamptz not null default (now() at time zone 'utc'),
    updated_at  timestamptz not null default (now() at time zone 'utc')
);
create unique index if not exists tg_private_chat_user_artefacts_unique_idx on tg_private_chat_user_artefacts (telegram_id, chat_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
