package pull_request

import (
	"context"
	"fmt"
	"github.com/martyushova/pull-request/internal/model"
)

type Service struct {
	pullRequestRepository pullRequestRepository
	userRepository        userRepository
}

func NewService(
	pullRequestRepository pullRequestRepository,
	userRepository userRepository,
) *Service {
	return &Service{
		pullRequestRepository: pullRequestRepository,
		userRepository:        userRepository,
	}
}

func (s *Service) CreatePullRequest(ctx context.Context, pullRequest *model.PullRequest) (*model.PullRequest, error) {
	// TODO тут должна быть транзакция, но я не успеваю :(
	// https://github.com/avito-tech/go-transaction-manager
	teamUserIDs, err := s.userRepository.ListMembersByUserID(ctx, pullRequest.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("s.userRepository.ListMembersByUserID: %w", err)
	}

	err = pullRequest.AssignReviewers(teamUserIDs)
	if err != nil {
		return nil, fmt.Errorf("pullRequest.AssignReviewers: %w", err)
	}
	pullRequest.Status = model.PullRequestStatusOpen

	resPR, err := s.pullRequestRepository.CreatePullRequest(ctx, pullRequest)
	if err != nil {
		return nil, fmt.Errorf("s.pullRequestRepository.CreatePullRequest: %w", err)
	}

	for _, reviewer := range pullRequest.AssignedReviewers {
		err = s.pullRequestRepository.AddReviewer(ctx, pullRequest.ID, reviewer)
		if err != nil {
			return nil, fmt.Errorf("s.pullRequestRepository.AddReviewer: %w", err)
		}
	}
	resPR.AssignedReviewers = pullRequest.AssignedReviewers

	return resPR, nil
}

func (s *Service) MergePullRequest(ctx context.Context, pullRequestID model.PullRequestID) (*model.PullRequest, error) {
	pr, err := s.pullRequestRepository.MergePullRequest(ctx, pullRequestID)
	if err != nil {
		return nil, fmt.Errorf("s.pullRequestRepository.MergePullRequest: %w", err)
	}

	return pr, nil
}

func (s *Service) ReassignPullRequest(ctx context.Context, pullRequestID model.PullRequestID, oldReviewerID model.UserID) (*model.PullRequest, model.UserID, error) {
	pr, err := s.pullRequestRepository.GetPullRequest(ctx, pullRequestID)
	if err != nil {
		return nil, 0, fmt.Errorf("s.pullRequestRepository.GetPullRequest: %w", err)
	}
	if pr.Status == model.PullRequestStatusMerged {
		return nil, 0, model.ErrPRMerged
	}

	reviewers, err := s.pullRequestRepository.ListReviewers(ctx, pullRequestID)
	if err != nil {
		return nil, 0, fmt.Errorf("s.pullRequestRepository.ListReviewers: %w", err)
	}
	pr.AssignedReviewers = reviewers

	teamUserIDs, err := s.userRepository.ListMembersByUserID(ctx, oldReviewerID)
	if err != nil {
		return nil, 0, fmt.Errorf("s.userRepository.ListMembersByUserID: %w", err)
	}

	newReviewerID, err := pr.ReassignReviewer(oldReviewerID, teamUserIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("pr.ReassignReviewers: %w", err)
	}

	err = s.pullRequestRepository.UpdateReviewer(ctx, pullRequestID, oldReviewerID, newReviewerID)
	if err != nil {
		return nil, 0, fmt.Errorf("s.pullRequestRepository.UpdateReviewer: %w", err)
	}

	return pr, newReviewerID, nil
}
