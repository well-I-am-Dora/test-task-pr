package user

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
)

type userRepository interface {
	UpdateIsActive(ctx context.Context, userID model.UserID, isActive bool) (*model.User, error)
}

type pullRequestRepository interface {
	ListPullRequestsByReviewerID(ctx context.Context, reviewerID model.UserID) ([]*model.PullRequest, error)
}
