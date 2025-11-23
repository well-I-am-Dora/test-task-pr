package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/martyushova/pull-request/internal/model"
	"net/http"
)

func (s *Server) PostPullRequestCreate(ctx *gin.Context) {
	req, err := s.getAndValidatePostPullRequestCreateJSONRequestBody(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pr, err := toModelPullRequest(req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pr, err = s.pullRequestService.CreatePullRequest(ctx, pr)
	switch {
	case err == nil:
	case errors.Is(err, model.ErrAlreadyExists):
		message := fmt.Sprintf("PR %s already exists", req.PullRequestId)
		ctx.JSON(http.StatusConflict, errResponse{Error: errData{Code: "PR_EXISTS", Message: message}})
		return
	default:
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, map[string]interface{}{"pr": toApiPullRequest(pr)})
}

func (s *Server) getAndValidatePostPullRequestCreateJSONRequestBody(ctx *gin.Context) (*PostPullRequestCreateJSONRequestBody, error) {
	var req PostPullRequestCreateJSONRequestBody

	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, errBadRequest
	}

	return &req, nil
}

func (s *Server) PostPullRequestMerge(ctx *gin.Context) {
	req, err := s.getAndValidatePostPullRequestMergeJSONRequestBody(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	prID, err := model.NewPullRequestIDFromString(req.PullRequestId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pr, err := s.pullRequestService.MergePullRequest(ctx, prID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{"pr": toApiPullRequest(pr)})
}

func (s *Server) getAndValidatePostPullRequestMergeJSONRequestBody(ctx *gin.Context) (*PostPullRequestMergeJSONRequestBody, error) {
	var req PostPullRequestMergeJSONRequestBody

	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, errBadRequest
	}

	return &req, nil
}

func (s *Server) PostPullRequestReassign(ctx *gin.Context) {
	req, err := s.getAndValidatePostPullRequestReassignJSONRequestBody(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	prID, err := model.NewPullRequestIDFromString(req.PullRequestId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	userID, err := model.NewUserIDFromString(req.OldUserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pr, newUserID, err := s.pullRequestService.ReassignPullRequest(ctx, prID, userID)
	switch {
	case err == nil:
	case errors.Is(err, model.ErrPRMerged):
		ctx.JSON(http.StatusConflict, errResponse{Error: errData{Code: "PR_MERGED", Message: "cannot reassign on merged PR"}})
		return
	case errors.Is(err, model.ErrNoAssigned):
		ctx.JSON(http.StatusConflict, errResponse{Error: errData{Code: "NOT_ASSIGNED", Message: "reviewer is not assigned to this PR"}})
		return
	case errors.Is(err, model.ErrNoCandidate):
		ctx.JSON(http.StatusConflict, errResponse{Error: errData{Code: "NO_CANDIDATE", Message: "no active replacement candidate in team"}})
		return
	default:
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, map[string]interface{}{"pr": toApiPullRequest(pr), "replaced_by": newUserID.String()})
}

func (s *Server) getAndValidatePostPullRequestReassignJSONRequestBody(ctx *gin.Context) (*PostPullRequestReassignJSONRequestBody, error) {
	var req PostPullRequestReassignJSONRequestBody

	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, errBadRequest
	}

	return &req, nil
}
