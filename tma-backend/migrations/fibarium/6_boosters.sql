-- +goose Up
-- +goose StatementBegin

create table if not exists nft_collections
(
    id         bigint generated always as identity primary key,
    address    text        not null,
    name       text        not null,
    is_active  boolean     not null default false,
    metadata   jsonb                default null,
    chain_id   integer              default 0,
    created_at timestamptz not null default (now() at time zone 'UTC'),
    updated_at timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists nft_collections_unique_idx on nft_collections (chain_id, address);
create index if not exists nft_collections_metadata_idx on nft_collections using gin (metadata) where metadata is not null;
alter table nft_collections
    add constraint nft_collections_address_length_ck check (char_length(address) > 0);

create table if not exists fibarium_frens
(
    id                bigint generated always as identity primary key,
    nft_collection_id bigint      not null references nft_collections (id) on delete restrict,
    index             bigint               default 0,
    address           text        not null,
    owner_address     text        not null,
    name              text        not null,
    description       text        not null,
    image             text        not null,               -- copper.jpg, gold.jpg, silver.jpg
    rarity            text        not null,               -- copper, gold, silver
    attributes        jsonb       not null,
    is_active         boolean     not null default false, -- active or burned
    chain_id          integer     not null default 0,
    updated_at        timestamptz not null default (now() at time zone 'utc'),
    created_at        timestamptz not null default (now() at time zone 'utc')
);
create unique index if not exists fibarium_frens_unique_index_idx on fibarium_frens (index);

create table if not exists boosters
(
    id                integer generated always as identity primary key,
    name              text        not null,
    is_active         boolean     not null default false,
    type              integer     not null default 0, -- unknown, offchain item, nft
    prop_data         jsonb       not null,
    warmup_time       integer     not null default 0,
    life_time         integer              default null,
    booster_group     integer     not null default 0,
    priority_in_group integer     not null default 0,
    created_at        timestamptz not null default (now() at time zone 'UTC'),
    updated_at        timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists boosters_unique_idx on boosters (type);
create index if not exists boosters_prop_data_idx on boosters using gin (prop_data);

create table if not exists user_boosters
(
    id           integer generated always as identity primary key,
    user_id      integer     not null references users (id) on delete cascade,
    booster_id   integer     not null references boosters (id) on delete cascade,
    started_at   timestamptz          default null, -- x = currentTime + boosters.warmup_time
    completed_at timestamptz          default null, -- x + boosters.lifetime
    status       integer     not null default 0,
    created_at   timestamptz not null default (now() at time zone 'UTC'),
    updated_at   timestamptz not null default (now() at time zone 'UTC')
);

create table if not exists user_privileges
(
    id                      integer generated always as identity primary key,
    user_id                 integer     not null references users (id) on delete cascade,
    pointer_boost           integer     not null default 0, -- +5% +10% +15%
    min_withdrawal_usd      integer     not null default 0,
    has_withdrawal_priority boolean     not null default false,
    max_ton_wallets         integer     not null default 1,
    created_at              timestamptz not null default (now() at time zone 'UTC'),
    updated_at              timestamptz not null default (now() at time zone 'UTC')
);
create unique index user_privileges_unique_index on user_privileges (user_id);
alter table user_privileges
    add constraint user_privileges_min_withdrawal_usd_ck check (min_withdrawal_usd > 0);
alter table user_privileges
    add constraint user_privileges_max_ton_wallets_ck check (max_ton_wallets > 0);
alter table user_privileges
    add constraint user_privileges_pointer_boost_ck check (pointer_boost >= 0);

alter table shop_items
    add booster_id integer default null;

alter table shop_items
    add constraint shop_items_booster_id_fk
        foreign key (booster_id) references boosters on delete restrict;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
