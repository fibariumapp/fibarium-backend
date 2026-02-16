-- +goose Up
-- +goose StatementBegin

create table if not exists user_products
(
    id           bigint generated always as identity primary key,
    user_id      integer     not null references users (id) on delete restrict,
    shop_item_id uuid        not null references shop_items (id) on delete restrict,
    is_active    boolean     not null default false,
    deadline_at  timestamptz          default null,
    created_at   timestamptz not null default (now() at time zone 'UTC'),
    updated_at   timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists user_products_idx on user_products using btree (deadline_at, is_active) where deadline_at is not null and is_active = true;

create table if not exists withdrawal_orders
(
    id           uuid primary key,
    user_id      integer          not null references users (id) on delete restrict,
    currency_id  uuid             not null references currencies (id) on delete restrict,
    user_address text             not null,
    amount       double precision not null,
    status       integer          not null default 0,    -- unknown, active, approved, rejected, completed
    hash         text                      default null, -- onchain / offchain hash
    completed_at timestamptz               default null,
    created_at   timestamptz      not null default (now() at time zone 'UTC'),
    updated_at   timestamptz      not null default (now() at time zone 'UTC')
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
