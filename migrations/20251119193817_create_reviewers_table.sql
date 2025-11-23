-- +goose Up
-- +goose StatementBegin
CREATE TABLE reviewers
(
    PRIMARY KEY (pull_request_id, reviewer_id),
    pull_request_id INTEGER NOT NULL REFERENCES pull_requests(id),
    reviewer_id INTEGER NOT NULL REFERENCES users(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE reviewers;
-- +goose StatementEnd