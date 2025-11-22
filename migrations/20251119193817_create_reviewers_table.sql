-- +goose Up
-- +goose StatementBegin
CREATE TABLE reviewers
(
    PRIMARY KEY (pull_request_id, reviewer_id),
    pull_request_id UUID NOT NULL REFERENCES pull_requests_pkey,
    reviewer_id UUID NOT NULL REFERENCES users_pkey,
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE reviewers;
-- +goose StatementEnd