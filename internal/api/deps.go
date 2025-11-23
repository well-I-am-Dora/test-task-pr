package api

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
)

type teamService interface {
	GetTeam(ctx context.Context, name string) (*model.Team, error)
	CreateTeam(ctx context.Context, team *model.Team) (*model.Team, error)
}

type userService interface {
	SetUserIsActive(ctx context.Context, userID model.UserID, active bool) (*model.User, error)
	ListAssignedPullRequests(ctx context.Context, userID model.UserID) ([]*model.PullRequest, error)
}

type pullRequestService interface {
	CreatePullRequest(ctx context.Context, pullRequest *model.PullRequest) (*model.PullRequest, error)
	MergePullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error)
	ReassignPullRequest(ctx context.Context, pullRequestID model.PullRequestID, userID model.UserID) (*model.PullRequest, model.UserID, error)
}
