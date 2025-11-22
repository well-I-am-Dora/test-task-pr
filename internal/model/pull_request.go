package model

type PullRequestState int

const (
	PullRequestStateOpen   PullRequestState = 1
	PullRequestStateMerged PullRequestState = 2
)

type PullRequest struct {
	ID            string
	Name          string
	AuthorID      string
	State         PullRequestState
	ReviewersList []string
}
