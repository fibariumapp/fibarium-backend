-- +goose Up
-- +goose StatementBegin

create table if not exists ts_user_balance_history
(
    user_id       integer          not null,
    external_id   integer          null,
    external_type integer          null,                  -- task, achievement
    balance       double precision not null default 0,
    currency_type integer          not null default 0,    -- unknown, points, stars
    reason        jsonb                     default null, -- {"prop_id":"123"}, {"contract":"0x0000", "hash":"0x01123"}, {"invite":"user_id"}
    is_earned     boolean          not null default true, -- earned / spent
    timestamp     timestamptz      not null default (now() at time zone 'UTC')
);
select create_hypertable('ts_user_balance_history', 'timestamp',
                         if_not_exists => true, chunk_time_interval => interval '7 days');

create table if not exists currencies
(
    id                     uuid primary key          default gen_random_uuid(),
    name                   text             not null,
    symbol                 text             not null,
    type                   integer          not null default 0, -- unknown, points, stars, ton
    active_for_payments    bool             not null default false,
    active_for_withdrawals bool             not null default false,
    price_usd              double precision not null default 0,
    chain_id               integer          not null default 0, -- unknown, eth, bsc, ton
    created_at             timestamptz      not null default (now() at time zone 'UTC'),
    updated_at             timestamptz      not null default (now() at time zone 'UTC')
);
create unique index if not exists currencies_unique_idx on currencies using btree (symbol, chain_id);
create index if not exists currencies_type_idx on currencies using btree (type);

create table if not exists user_balances
(
    id            integer generated always as identity primary key,
    user_id       integer          not null references users (id) on delete restrict,
    currency_id   uuid             not null references currencies (id) on delete restrict,
    balance       double precision not null default 0,
    total_balance double precision not null default 0,
    created_at    timestamptz      not null default (now() at time zone 'UTC'),
    updated_at    timestamptz      not null default (now() at time zone 'UTC')
);
create unique index if not exists user_balances_unique_idx on user_balances using btree (user_id, currency_id);

create table if not exists shop_items
(
    id              uuid primary key          default gen_random_uuid(),
    currency_id     uuid             not null references currencies (id) on delete restrict,
    name            text             not null,
    description     text             not null,              -- important for payment description
    image_url       text                      default null,
    price           double precision not null default 0,
    status          integer          not null default 0,    -- unknown/active/disabled
    category        integer          not null default 0,    -- spinner, guild, shop, service
    payload         jsonb            not null,              -- {"guild_id","access/unbun/AI"}
    can_be_stacked  boolean          not null default false,-- can be stacked +3+3+3+3 (spinner) or one time
    total_items     integer          not null default 0,
    available_items integer          not null default 0,
    deadline_at     timestamptz               default null, -- sale open before
    created_at      timestamptz      not null default (now() at time zone 'UTC'),
    updated_at      timestamptz      not null default (now() at time zone 'UTC')
);
create index if not exists shop_items_payload_idx on shop_items using gin (payload) where payload is not null;

create table if not exists payments
(
    id                  uuid primary key          default gen_random_uuid(),
    shop_item_id        uuid             null references shop_items (id) on delete restrict,
    currency_id         uuid             not null references currencies (id) on delete restrict,
    user_id             integer          not null references users (id) on delete restrict,
    price               double precision not null default 0,
    status              integer          not null default 0,
    payment_method      text             not null,              -- unknown, telegram
    payment_link        text                      default null, -- invoice link
    external_payment_id text                      default null,
    created_at          timestamptz      not null default (now() at time zone 'UTC'),
    updated_at          timestamptz      not null default (now() at time zone 'UTC')
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
