-- +goose Up
-- +goose StatementBegin

create table if not exists nft_collections
(
    id         bigint generated always as identity primary key,
    address    text        not null,
    status     integer     not null default 0, -- started / completed
    metadata   jsonb                default null,
    chain_id   integer              default 0,
    created_at timestamptz not null default (now() at time zone 'UTC'),
    updated_at timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists nft_collections_unique_idx on nft_collections (chain_id, address);
create index if not exists nft_collections_metadata_idx on nft_collections using gin (metadata);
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
    image             text        not null,
    rarity            text        not null,
    attributes        jsonb       not null,
    status            integer              default 0, -- active, burned
    chain_id          integer              default 0,
    updated_at        timestamptz not null default (now() at time zone 'utc'),
    created_at        timestamptz not null default (now() at time zone 'utc')
);
create unique index if not exists fibarium_frens_unique_index_idx on fibarium_frens (index);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
