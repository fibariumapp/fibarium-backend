-- +goose Up
-- +goose StatementBegin

alter table tg_game_spins
    add probability float default 0.0;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- +goose StatementEnd
