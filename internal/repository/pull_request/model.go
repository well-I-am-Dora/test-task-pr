package pull_request

import (
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
	"time"
	//	"github.com/samber/lo"
)

// PullRequest - модель pull request'a
type PullRequest struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	AuthorID int64  `db:"author_id"`
	Status   int    `db:"status"`

	CreatedAt time.Time  `db:"created_at"`
	MergedAt  *time.Time `db:"merged_at"`
}

func toModel(in *PullRequest) *model.PullRequest {
	return &model.PullRequest{
		ID:        model.PullRequestID(in.ID),
		Name:      in.Name,
		AuthorID:  model.UserID(in.AuthorID),
		Status:    model.PullRequestStatus(in.Status),
		CreatedAt: in.CreatedAt,
		MergedAt:  in.MergedAt,
	}
}

func toModels(in []*PullRequest) []*model.PullRequest {
	return lo.Map(
		in,
		func(item *PullRequest, index int) *model.PullRequest {
			return toModel(item)
		},
	)
}
