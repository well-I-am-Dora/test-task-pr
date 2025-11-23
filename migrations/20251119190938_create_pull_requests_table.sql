-- +goose Up
-- +goose StatementBegin
CREATE TABLE pull_requests
(
    id INTEGER CONSTRAINT pull_requests_pkey PRIMARY KEY,
    name TEXT NOT NULL,
    author_id INTEGER NOT NULL REFERENCES users(id),
    status INTEGER,
    created_at TIMESTAMPTZ DEFAULT now() NOT NULL,
    merged_at TIMESTAMPTZ
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE pull_requests;
-- +goose StatementEnd