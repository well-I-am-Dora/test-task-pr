-- +goose Up
-- +goose StatementBegin
CREATE TABLE teams
(
    name text NOT NULL CONSTRAINT teams_pkey PRIMARY KEY,

    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX teams_name_idx ON teams(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE teams;
-- +goose StatementEnd