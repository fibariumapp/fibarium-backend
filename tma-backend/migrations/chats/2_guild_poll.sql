-- +goose Up
-- +goose StatementBegin

create table if not exists tg_guild_polls
(
    id             integer generated always as identity primary key,
    poll_id        text        not null,
    chat_id        bigint      not null,
    question       text        not null,
    explanation    text                 default null,
    options        text[]      not null,
    correct_index  smallint    not null,
    points         integer     not null default 0,
    bot_admin_id   bigint               default 0,    -- guild admin telegram id
    status         integer     not null default 0,    -- 0 - disable, 1 - active, 2 - completed
    llm_model_name text                 default null, -- chatgpt, qwen, ...
    llm_params     jsonb                default null,
    deadline_at    timestamptz          default null,
    created_at     timestamptz not null default (now() at time zone 'UTC'),
    updated_at     timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists tg_guild_polls_unique_idx on tg_guild_polls using btree (poll_id);
alter table tg_guild_polls
    add constraint tg_guild_polls_question_length_ck check (char_length(question) > 0);
alter table tg_guild_polls
    add constraint tg_guild_polls_bot_admin_id_ck check (bot_admin_id > 0);
alter table tg_guild_polls
    add constraint tg_guild_polls_correct_index_ck check (correct_index >= 0);

create table if not exists ts_guild_poll_history
(
    poll_id     text        not null,
    telegram_id bigint      not null,
    is_correct  boolean     not null default false,
    timestamp   timestamptz not null default (now() at time zone 'utc')
);
create index if not exists ts_guild_poll_history_index_idx on ts_guild_poll_history (poll_id desc, timestamp desc);
create index if not exists ts_guild_poll_history_correct_index_idx on ts_guild_poll_history (poll_id desc, is_correct desc, timestamp desc);
select create_hypertable('ts_guild_poll_history', 'timestamp',
                         if_not_exists => true, chunk_time_interval => interval '3 days');

create table if not exists tg_ai_validate_posts
(
    id             integer generated always as identity primary key,
    chat_id        bigint      not null,
    type_post      smallint    not null default 0,    -- 0 unknown, 1 - quiz poll
    message        text                 default null,
    prop_data      jsonb                default null,
    bot_admin_id   bigint               default 0,    -- guild admin telegram id
    status         integer     not null default 0,    -- 0 - disable, 1 - active
    creator        jsonb                default null,
    llm_model_name text                 default null, -- chatgpt, qwen, ...
    llm_params     jsonb                default null,
    deadline_at    timestamptz          default null,
    created_at     timestamptz not null default (now() at time zone 'UTC'),
    updated_at     timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists tg_ai_validate_posts_unique_idx on tg_ai_validate_posts using btree (chat_id);
create index if not exists tg_ai_validate_posts_bot_admin_id_idx on tg_ai_validate_posts using btree (bot_admin_id);
alter table tg_ai_validate_posts
    add constraint tg_ai_validate_posts_name_length_ck check (char_length(message) > 0);
alter table tg_ai_validate_posts
    add constraint tg_ai_validate_posts_bot_admin_id_ck check (bot_admin_id > 0);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
