-- +goose Up
-- +goose StatementBegin

create schema if not exists public;

create table if not exists contracts
(
    id               integer generated always as identity primary key,
    contract_address text        not null,
    name             text                 default null,
    description      text                 default null,
    prop_data        jsonb                default null, -- has_task, has_booster, has_guild
    chain_id         integer     not null,
    status           integer     not null default 0, -- started / completed
    created_at       timestamptz not null default (now() at time zone 'UTC'),
    updated_at       timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists contracts_unique_idx on contracts (chain_id, contract_address);
create index if not exists contracts_prop_data_idx on contracts using gin (prop_data);
alter table contracts
    add constraint contracts_address_length_ck check (char_length(contract_address) > 0);
alter table contracts
    add constraint contracts_chain_id_ck check (chain_id > 0);

create table if not exists ton_transactions
(
    id               bigint generated always as identity primary key,
    hash             text        not null,
    contract_address text        not null,
    user_address     text        not null,
    prop_data        jsonb                default null,
    seq_no           bigint      not null default 0,
    shard_id         bigint      not null default 0,
    work_chain       integer     not null default 0,
    created_at       timestamptz not null default (now() at time zone 'utc')
);
create unique index if not exists ton_transactions_user_address_idx on ton_transactions (user_address, hash);
create index if not exists ton_transactions_contract_from_idx on ton_transactions (user_address, contract_address);
create index if not exists ton_transactions_user_address_idx on ton_transactions (user_address);
create index if not exists ton_transactions_prop_data_idx on ton_transactions using gin (prop_data);

create table if not exists ton_wallets
(
    id                 integer generated always as identity primary key,
    user_id            bigint               default null,
    wallet             text        not null,
    raw_wallet         text        not null,              -- 0:address
    is_custodial       boolean     not null default true, -- user doesnt have PK
    telegram_id        integer              default null,
    is_telegram_wallet boolean              default null,
    created_at         timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists user_wallets_id_idx on ton_wallets using btree (wallet);
create unique index if not exists user_wallets_raw_id_idx on ton_wallets using btree (raw_wallet) where raw_wallet != '';
create index if not exists user_wallets_telegram_id_idx on ton_wallets using btree (telegram_id) where telegram_id is not null;
create index if not exists user_wallets_user_id_idx on ton_wallets using btree (user_id) where user_id is not null;

create table if not exists farcaster_wallets
(
    id           integer generated always as identity primary key,
    user_id      bigint               default null,
    fid          bigint      not null default 0,
    wallet       text        not null default '',
    is_custodial boolean     not null default true,
    created_at   timestamptz not null default (now() at time zone 'UTC'),
    updated_at   timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists farcaster_custody_fid_idx on farcaster_wallets using btree (fid);
create unique index if not exists farcaster_custody_unique_idx on farcaster_wallets using btree (fid, wallet);
alter table farcaster_wallets
    add constraint farcaster_wallets_fid_ck check (fid > 0);
alter table farcaster_wallets
    add constraint farcaster_wallets_wallet_ck check (char_length(wallet) > 0);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
