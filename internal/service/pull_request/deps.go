package pull_request

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
)

//go:generate mockgen -source $GOFILE -destination mocks/deps.mock.go -package=mock_pull_request

type pullRequestRepository interface {
	CreatePullRequest(ctx context.Context, request *model.PullRequest) (*model.PullRequest, error)
	AddReviewer(ctx context.Context, pullRequestID model.PullRequestID, userID model.UserID) error
	MergePullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error)
	UpdateReviewer(
		ctx context.Context,
		pullRequestID model.PullRequestID,
		oldReviewerID model.UserID,
		newReviewerID model.UserID,
	) error
	GetPullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error)
	ListReviewers(ctx context.Context, pullRequestID model.PullRequestID) ([]model.UserID, error)
}

type userRepository interface {
	ListUsersByTeamName(ctx context.Context, teamID string) ([]*model.User, error)
	ListMembersByUserID(ctx context.Context, userID model.UserID) ([]model.UserID, error)
}
