-- +goose Up
-- +goose StatementBegin
CREATE TABLE users
(
    id UUID DEFAULT uuid_generate_v4() NOT NULL CONSTRAINT users_pkey PRIMARY KEY,
    name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    team_id UUID NOT NULL REFERENCES teams_pkey,
);
CREATE INDEX users_team_id_idx ON users(team_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE users;
-- +goose StatementEnd