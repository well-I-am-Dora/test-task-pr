-- +goose Up
-- +goose StatementBegin
CREATE TABLE users
(
    id INTEGER CONSTRAINT users_pkey PRIMARY KEY,
    name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    team_name TEXT NOT NULL REFERENCES teams(name)
);
CREATE INDEX users_team_name_idx ON users(team_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE users;
-- +goose StatementEnd