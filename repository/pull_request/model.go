package pull_request

import (
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
	//	"github.com/samber/lo"
)

// PullRequest - модель pull request'a
type PullRequest struct {
	ID       string `db:"id"`
	Name     string `db:"name"`
	AuthorID string `db:"author_id"`
	State    int    `db:"state"`
	//ReviewersList *string `db:"parent_comment_id"`
}

func toModel(in *PullRequest) *model.PullRequest {
	return &model.PullRequest{
		ID:       in.ID,
		Name:     in.Name,
		AuthorID: in.AuthorID,
		State:    model.PullRequestState(in.State),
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
