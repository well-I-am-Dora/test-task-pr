package model

import (
	"fmt"
	"github.com/samber/lo"
	"math/rand"
	"slices"
	"strconv"
	"time"
)

type PullRequestStatus int

const (
	PullRequestStatusOpen   PullRequestStatus = 1
	PullRequestStatusMerged PullRequestStatus = 2
)

func (s PullRequestStatus) String() string {
	toString := map[PullRequestStatus]string{
		1: "OPEN",
		2: "MERGED",
	}

	return toString[s]
}

type PullRequestID int64

func NewPullRequestIDFromString(s string) (PullRequestID, error) {
	if len(s) < 4 {
		return 0, ErrInvalidArgument
	}

	raw, err := strconv.ParseInt(s[3:], 10, 64)
	if err != nil {
		return 0, ErrInvalidArgument
	}

	return PullRequestID(raw), nil
}

func (u PullRequestID) String() string {
	return fmt.Sprintf("pr-%d", int64(u))
}

type PullRequest struct {
	ID        PullRequestID
	Name      string
	AuthorID  UserID
	Status    PullRequestStatus
	CreatedAt time.Time
	MergedAt  *time.Time

	AssignedReviewers []UserID
}

// AssignReviewers назначает ревьюеров из списка команды
func (pr *PullRequest) AssignReviewers(teamUserIDs []UserID) error {
	// Автор не может быть ревьюером
	teamUserIDs = lo.Filter(teamUserIDs, func(item UserID, index int) bool {
		return item != pr.AuthorID
	})

	if len(teamUserIDs) <= 2 {
		pr.AssignedReviewers = teamUserIDs
		return nil
	}

	firstReviewer := rand.Intn(len(teamUserIDs))
	secondReviewer := rand.Intn(len(teamUserIDs))
	for firstReviewer == secondReviewer {
		secondReviewer = rand.Intn(len(teamUserIDs))
	}
	pr.AssignedReviewers = append(pr.AssignedReviewers, teamUserIDs[firstReviewer], teamUserIDs[secondReviewer])

	return nil
}

// ReassignReviewer переназначить ревьюера
func (pr *PullRequest) ReassignReviewer(oldReviewer UserID, teamUserIDs []UserID) (UserID, error) {
	if !slices.Contains(pr.AssignedReviewers, oldReviewer) {
		return 0, ErrNoAssigned
	}

	teamUserIDs = lo.Filter(teamUserIDs, func(item UserID, index int) bool {
		return item != pr.AuthorID && !lo.Contains(pr.AssignedReviewers, item)
	})

	if len(teamUserIDs) == 0 {
		return 0, ErrNoCandidate
	}

	pr.AssignedReviewers = lo.Filter(pr.AssignedReviewers, func(item UserID, index int) bool {
		return item != oldReviewer
	})

	newReviewer := teamUserIDs[rand.Intn(len(teamUserIDs))]

	pr.AssignedReviewers = append(pr.AssignedReviewers, newReviewer)

	return newReviewer, nil
}
