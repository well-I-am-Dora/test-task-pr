package user

import (
	"context"
	"fmt"
	"github.com/martyushova/pull-request/internal/model"
)

type Service struct {
	userRepository        userRepository
	pullRequestRepository pullRequestRepository
}

func NewService(
	userRepository userRepository,
	pullRequestRepository pullRequestRepository,
) *Service {
	return &Service{
		userRepository:        userRepository,
		pullRequestRepository: pullRequestRepository,
	}
}

// ListAssignedPullRequests Возвращает список pull-requests по id ревьюера
func (s *Service) ListAssignedPullRequests(ctx context.Context, userID model.UserID) ([]*model.PullRequest, error) {
	pullRequest, err := s.pullRequestRepository.ListPullRequestsByReviewerID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("s.pullRequestRepository.ListPullRequestsByReviewerID: %w", err)
	}

	return pullRequest, nil
}

// SetUserIsActive устанавливает значение IsActive для пользователя
func (s *Service) SetUserIsActive(ctx context.Context, userID model.UserID, active bool) (*model.User, error) {
	user, err := s.userRepository.UpdateIsActive(ctx, userID, active)
	if err != nil {
		return nil, fmt.Errorf("s.userRepository.UpdateIsActive: %w", err)
	}

	return user, nil
}
