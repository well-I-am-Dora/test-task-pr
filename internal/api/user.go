package api

import (
	"github.com/gin-gonic/gin"
	"github.com/martyushova/pull-request/internal/model"
	"net/http"
)

func (s *Server) GetUsersGetReview(ctx *gin.Context, params GetUsersGetReviewParams) {
	userID, err := model.NewUserIDFromString(params.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pullRequests, err := s.userService.ListAssignedPullRequests(ctx, userID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{"user_id": params.UserId, "pull_requests": toApiPullRequests(pullRequests)})
}

func (s *Server) PostUsersSetIsActive(ctx *gin.Context) {
	req, err := s.getAndValidatePostUsersSetIsActive(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	userID, err := model.NewUserIDFromString(req.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	user, err := s.userService.SetUserIsActive(ctx, userID, req.IsActive)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{"user": toApiUser(user)})
}

func (s *Server) getAndValidatePostUsersSetIsActive(ctx *gin.Context) (*PostUsersSetIsActiveJSONRequestBody, error) {
	var req PostUsersSetIsActiveJSONRequestBody

	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, errBadRequest
	}

	return &req, nil
}
