-- +goose Up
-- +goose StatementBegin

create table if not exists achievements
(
    id          integer generated always as identity primary key,
    logo_url    text        not null,
    name        text        not null,
    banner_url  text                 default null, -- send in bot image
    description text                 default null,
    type        integer     not null default 0,    -- unspecified / first_spin / first_task / first_guild
    points      integer     not null default 0,
    is_active   boolean     not null default false,
    prop_data   jsonb                default null, -- {'chat_id':'x', 'link':'t.me/chat'}
    created_at  timestamptz not null default (now() at time zone 'UTC'),
    updated_at  timestamptz not null default (now() at time zone 'UTC')
);
create unique index if not exists achievements_type_unique_idx on achievements using btree (type);
create index if not exists achievements_prop_data_idx on achievements using gin (prop_data) where prop_data is not null;
create index if not exists achievements_points_idx on achievements using btree (points);

alter table achievements
    add constraint achievements_name_ck check (char_length(name) > 0);
alter table achievements
    add constraint achievements_logo_url_ck check (char_length(logo_url) > 0);

create table if not exists user_achievements
(
    id         integer generated always as identity primary key,
    user_id    integer     not null references users (id) on delete cascade,
    ach_id     integer     not null references achievements (id) on delete cascade,
    is_claimed bool        not null default false,
    points     integer     not null default 0,
    created_at timestamptz not null default (now() at time zone 'UTC'),
    updated_at timestamptz not null default (now() at time zone 'UTC')
);
create index if not exists user_achievements_user_id_idx on user_achievements using btree (user_id);
create index if not exists user_achievements_ach_id_idx on user_achievements using btree (ach_id);
create unique index if not exists user_achievements_user_prop_id_idx on user_achievements using btree (user_id, ach_id);

alter table user_points_history
    add ach_id integer default null;

alter table user_points_history
    add constraint user_points_history_ach_id_fk
        foreign key (ach_id) references achievements on delete restrict;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
