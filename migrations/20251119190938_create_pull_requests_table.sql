-- +goose Up
-- +goose StatementBegin
CREATE TABLE pull_requests
(
    id UUID DEFAULT uuid_generate_v4() NOT NULL CONSTRAINT pull_requests_pkey PRIMARY KEY,
    name TEXT NOT NULL,
    author_id UUID NOT NULL REFERENCES users_pkey,
    state INTEGER,
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE pull_requests;
-- +goose StatementEnd