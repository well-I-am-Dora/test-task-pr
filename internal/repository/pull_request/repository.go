package pull_request

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	"github.com/martyushova/pull-request/internal/model"
	"github.com/martyushova/pull-request/internal/repository"
	"github.com/samber/lo"
	"time"
)

// Repository репозиторий pull request'ов
type Repository struct {
	db *sqlx.DB
}

// NewRepository создает экземпляр репозитория pull request'ов
func NewRepository(
	db *sqlx.DB,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreatePullRequest(ctx context.Context, request *model.PullRequest) (*model.PullRequest, error) {
	query := `INSERT INTO pull_requests (id, name, author_id, status, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING *;`
	pullRequest := PullRequest{}
	err := r.db.QueryRowxContext(ctx, query, request.ID, request.Name, request.AuthorID, request.Status, time.Now()).StructScan(&pullRequest)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&pullRequest), nil
}

func (r *Repository) AddReviewer(ctx context.Context, pullRequestID model.PullRequestID, userID model.UserID) error {
	query := `INSERT INTO reviewers (pull_request_id, reviewer_id) VALUES ($1, $2);`
	err := r.db.QueryRowxContext(ctx, query, pullRequestID, userID).Err()
	if err != nil {
		return repository.HandleError(err)
	}

	return nil
}

func (r *Repository) GetPullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error) {
	query := `
        SELECT 
            id, 
            name, 
            author_id, 
            status, 
            created_at, 
            merged_at
        FROM pull_requests 
        WHERE id = $1
    `

	var pr PullRequest

	err := r.db.GetContext(ctx, &pr, query, pullRequestID)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&pr), nil
}

func (r *Repository) ListReviewers(ctx context.Context, pullRequestID model.PullRequestID) ([]model.UserID, error) {
	query := `
		SELECT reviewer_id
		FROM reviewers 
		WHERE pull_request_id = $1
	`

	var reviewers []model.UserID
	err := r.db.SelectContext(ctx, &reviewers, query, pullRequestID)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return reviewers, nil
}

func (r *Repository) UpdatePullRequest(ctx context.Context, pullRequestID model.PullRequestID, request *model.PullRequest) (*model.PullRequest, error) {
	query := `UPDATE pull_requests SET
                         id = $1,
                         name = $2,
                         author_id = $3,
                         status = $4
                     WHERE id = $5 RETURNING *;`
	pullRequest := PullRequest{}
	err := r.db.QueryRowxContext(ctx, query, request.ID, request.Name, request.AuthorID, request.Status, pullRequestID).StructScan(&pullRequest)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&pullRequest), nil
}

func (r *Repository) MergePullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error) {
	query := `UPDATE pull_requests SET
                     status = $1,
                     merged_at = $2
                     WHERE id = $3 and merged_at is NULL RETURNING *;`
	pullRequest := PullRequest{}
	err := r.db.QueryRowxContext(ctx, query, model.PullRequestStatusMerged, lo.ToPtr(time.Now()), pullRequestID).StructScan(&pullRequest)
	switch {
	case err == nil:
	case errors.Is(err, sql.ErrNoRows):
		return r.GetPullRequest(ctx, pullRequestID)
	default:
		return nil, repository.HandleError(err)
	}

	return toModel(&pullRequest), nil
}

func (r *Repository) UpdateReviewer(
	ctx context.Context,
	pullRequestID model.PullRequestID,
	oldReviewerID model.UserID,
	newReviewerID model.UserID,
) error {
	query := `UPDATE reviewers SET reviewer_id = $1 WHERE pull_request_id = $2 and reviewer_id = $3;`

	err := r.db.QueryRowxContext(ctx, query, newReviewerID, pullRequestID, oldReviewerID).Err()
	if err != nil {
		return repository.HandleError(err)
	}

	return nil
}

func (r *Repository) ListPullRequestsByReviewerID(ctx context.Context, reviewerID model.UserID) ([]*model.PullRequest, error) {
	query := `SELECT p.id, p.name, p.author_id, p.status FROM pull_requests p JOIN reviewers r ON p.id = r.pull_request_id WHERE r.reviewer_id = $1;`
	var pullRequests []*PullRequest
	err := r.db.SelectContext(ctx, &pullRequests, query, reviewerID)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModels(pullRequests), nil
}
