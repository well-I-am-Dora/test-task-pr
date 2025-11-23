package pull_request

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
	mock_pull_request "github.com/martyushova/pull-request/internal/service/pull_request/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"testing"
)

type testDeps struct {
	service *Service

	ctx  context.Context
	ctrl *gomock.Controller

	pullRequestRepository *mock_pull_request.MockpullRequestRepository
	userRepository        *mock_pull_request.MockuserRepository
}

func setupTestDeps(t *testing.T) *testDeps {
	deps := &testDeps{
		ctx:  context.Background(),
		ctrl: gomock.NewController(t),
	}

	deps.pullRequestRepository = mock_pull_request.NewMockpullRequestRepository(deps.ctrl)
	deps.userRepository = mock_pull_request.NewMockuserRepository(deps.ctrl)

	deps.service = NewService(deps.pullRequestRepository, deps.userRepository)

	return deps
}

func TestPullRequest_GetPullRequest(t *testing.T) {
	t.Parallel()

	in := &model.PullRequest{
		ID:       model.PullRequestID(1001),
		AuthorID: model.UserID(1),
		Name:     "Test Pull Request",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		deps := setupTestDeps(t)

		deps.userRepository.EXPECT().ListMembersByUserID(gomock.Any(), in.AuthorID).Return([]model.UserID{
			model.UserID(1),
			model.UserID(2),
			model.UserID(3),
		}, nil)

		deps.pullRequestRepository.EXPECT().CreatePullRequest(gomock.Any(), gomock.Any()).Return(in, nil)

		deps.pullRequestRepository.EXPECT().AddReviewer(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(2)

		res, err := deps.service.CreatePullRequest(deps.ctx, in)
		require.NoError(t, err)
		require.NotNil(t, res)
	})
}
