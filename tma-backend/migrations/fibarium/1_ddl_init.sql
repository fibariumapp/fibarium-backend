-- +goose Up
-- +goose StatementBegin

create schema if not exists public;

create table if not exists users
(
    id               integer generated always as identity primary key,
    external_id      uuid        not null,
    profile_img      text                 default null,
    username         text                 default null, -- main username
    description      text                 default null,
    role             integer     not null default 0,
    status           integer     not null default 0,
    balance_points   bigint      not null default 0,
    total_points     bigint      not null default 0,    -- total earned points
    total_ref_points bigint      not null default 0,    -- total earned points from referrals
    referral_code    text        not null,
    first_name       text                 default null,
    language_code    text        not null default 'en',
    telegram_id      bigint               default null,
    is_tg_premium    boolean              default null,
    is_web           boolean     not null default false,
    is_tma           boolean     not null default false,
    created_at       timestamptz not null default (now() at time zone 'UTC'),
    updated_at       timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists users_total_points_idx on users using btree (total_points); -- using for leaderboard
create unique index if not exists users_external_idx on users using btree (external_id);
create unique index if not exists users_telegram_id_idx on users using btree (telegram_id) where telegram_id is not null;
create unique index if not exists users_referral_code_idx on users using btree (referral_code);

create table if not exists referral_users
(
    id                 integer generated always as identity primary key,
    inviter_level_1_id integer not null references users (id)
        on update cascade
        on delete cascade,
    inviter_level_2_id integer references users (id)
        on update cascade
        on delete cascade,
    inviter_level_3_id integer references users (id)
        on update cascade
        on delete cascade,
    invited_user_id    integer     not null references users (id)
        on update cascade
        on delete cascade,
    updated_at         timestamptz not null default (now() at time zone 'UTC'),
    created_at         timestamptz not null default (now() at time zone 'UTC')
);

create table if not exists sessions
(
    id            integer generated always as identity primary key,
    user_id       integer     not null references users (id)
        on update cascade
        on delete cascade,
    refresh_token text        not null,
    fingerprint   bytea                default null,
    expired_at    timestamptz not null,
    created_at    timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists sessions_refresh_token_idx on sessions using btree (refresh_token);

create table if not exists properties
(
    id               integer generated always as identity primary key,
    prop_id          integer references properties (id) on delete restrict,
    external_id      uuid        not null,
    name             text        not null,
    description      text                 default null,
    short_info       text                 default null,  -- подсказка
    logo_urls        text[],
    category         integer     not null default 0,     -- unspecified / hidden / referral / all / tasks
    addons           integer     not null default 0,     -- ['ai','boost_points','new']
    type             integer     not null default 0,     -- unknown / 1-is_gm, 2-is_premium, 3-is_welcome / 4-ton wallet / 5-fibarium web bind / 6-referral, 7-join tg channel
    chain_id         integer     not null default 0,     -- if chain_id > 0 (need response logo chain url)
    points           integer     not null default 0,
    priority         integer     not null default 0,     -- default, middle, high (using for sorting)
    privacy_level    integer     not null default 0,
    platform_connect boolean     not null default false, -- twitter, gmail, warpcast, metamask
    is_active        boolean     not null default false,
    is_one_time      boolean     not null default true,
    is_web           boolean     not null default false,
    is_tma           boolean     not null default false,
    prop_data        jsonb                default null,  -- {'chat_id':'x', 'link':'t.me/chat'}
    deadline_at      timestamptz          default null,
    created_at       timestamptz not null default (now() at time zone 'UTC'),
    updated_at       timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists properties_name_unique_idx on properties using btree (name);
create index if not exists properties_platform_connect_idx on properties using btree (platform_connect);
create index if not exists properties_category_idx on properties using btree (category, priority desc);
alter table properties
    add constraint properties_name_ck check (char_length(name) > 0);

create table if not exists user_properties
(
    id         integer generated always as identity primary key,
    user_id    integer     not null references users (id) on delete cascade,
    prop_id    integer     not null references properties (id) on delete cascade,
    prop_data  jsonb                default null,
    is_claimed bool        not null default false,
    created_at timestamptz not null default (now() at time zone 'UTC'),
    updated_at timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists user_properties_user_id_idx on user_properties using btree (user_id);
create index if not exists user_properties_prop_id_idx on user_properties using btree (prop_id);
create index if not exists user_properties_prop_data_idx on user_properties using gin (prop_data) where prop_data is not null;
create unique index if not exists user_properties_user_prop_id_idx on user_properties using btree (user_id, prop_id);

create table if not exists user_points_history
(
    id            bigint generated always as identity primary key,
    user_id       integer     not null references users (id) on delete cascade,
    referral_id   integer     null references referral_users (id) on delete restrict,
    prop_id       integer     null references properties (id) on delete restrict,
    prop_daily_id integer     null references properties (id) on delete restrict,
    reason        jsonb                default null, -- {"prop_id":"123"}, {"contract":"0x0000", "hash":"0x01123"}, {"invite":"user_id"}
    points        integer     not null default 0,
    created_at    timestamptz not null default (now() at time zone 'UTC')
);

create table if not exists tg_user_game_spins
(
    id             integer generated always as identity primary key,
    user_id        integer     null references users (id) on delete restrict,
    spins          integer     not null default 8,
    created_at     timestamptz not null default (now() at time zone 'UTC'),
    updated_at     timestamptz not null default (now() at time zone 'UTC'),
    job_updated_at timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists tg_user_game_spins_unique on tg_user_game_spins using btree (user_id);

create table if not exists tg_game_spins
(
    id         integer generated always as identity primary key,
    title      text        not null,
    points     integer     not null default 0,
    increase   integer     not null default 0, -- increase +1/+2/+3 spins
    is_active  boolean     not null default false,
    created_at timestamptz not null default (now() at time zone 'UTC'),
    updated_at timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists tg_game_spins_unique on tg_game_spins using btree (title);
alter table tg_game_spins
    add constraint tg_game_spins_title_length_ck check (char_length(title) > 0);

create table if not exists tg_user_game_spins_history
(
    id         bigint generated always as identity primary key,
    user_id    integer     not null references users (id) on delete cascade,
    points     integer     not null default 0,
    created_at timestamptz not null default (now() at time zone 'UTC')
);

create table if not exists user_ready_tasks
(
    id         bigint generated always as identity primary key,
    user_id    integer     not null references users (id) on delete restrict,
    prop_id    integer     not null references properties (id) on delete restrict,
    prop_data  jsonb                default null,
    is_claimed bool        not null default false,
    created_at timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists user_ready_tasks_prop_data_idx on user_ready_tasks USING gin (prop_data);
create unique index if not exists user_ready_tasks_user_prop_id_idx on user_ready_tasks using btree (user_id, prop_id);

create table if not exists user_properties_daily_tasks
(
    id               bigint generated always as identity primary key,
    user_id          integer     not null references users (id) on delete restrict,
    prop_id          integer     not null references properties (id) on delete restrict,
    prop_data        jsonb                default null,
    next_bonus_after timestamptz not null default (now() at time zone 'UTC'),
    created_at       timestamptz not null default (now() at time zone 'UTC'),
    updated_at       timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists user_properties_daily_tasks_prop_data_idx on user_properties_daily_tasks using gin (prop_data) where prop_data is not null;
create index if not exists user_properties_daily_tasks_prop_id_idx on user_properties_daily_tasks using btree (user_id, prop_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
