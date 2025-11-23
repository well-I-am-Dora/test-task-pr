-- +goose Up
-- +goose StatementBegin
CREATE TABLE teams
(
    name VARCHAR(100) NOT NULL CONSTRAINT teams_pkey PRIMARY KEY
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE teams;
-- +goose StatementEnd