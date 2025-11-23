package api

import (
	"fmt"
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
)

func toModelPullRequest(in *PostPullRequestCreateJSONRequestBody) (*model.PullRequest, error) {
	prID, err := model.NewPullRequestIDFromString(in.PullRequestId)
	if err != nil {
		return nil, fmt.Errorf("model.NewPullRequestIDFromString: %w", err)
	}
	authorID, err := model.NewUserIDFromString(in.AuthorId)
	if err != nil {
		return nil, fmt.Errorf("model.NewUserIDFromString: %w", err)
	}

	return &model.PullRequest{
		ID:       prID,
		Name:     in.PullRequestName,
		AuthorID: authorID,
	}, nil
}

func toApiPullRequest(in *model.PullRequest) PullRequest {
	return PullRequest{
		PullRequestId:   in.ID.String(),
		PullRequestName: in.Name,
		AuthorId:        in.AuthorID.String(),
		Status:          PullRequestStatus(in.Status.String()),
		CreatedAt:       &in.CreatedAt,
		MergedAt:        in.MergedAt,
		AssignedReviewers: lo.Map(in.AssignedReviewers, func(item model.UserID, index int) string {
			return item.String()
		}),
	}
}

func toApiPullRequests(in []*model.PullRequest) []PullRequest {
	result := make([]PullRequest, 0, len(in))
	for _, pr := range in {
		resPR := toApiPullRequest(pr)
		result = append(result, resPR)
	}

	return result
}
