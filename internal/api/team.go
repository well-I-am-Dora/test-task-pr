package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/martyushova/pull-request/internal/model"
	"net/http"
)

// PostTeamAdd создает новую команду с участниками
func (s *Server) PostTeamAdd(ctx *gin.Context) {
	req, err := s.getAndValidatePostTeamAddJSONRequestBody(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	team, err := toModelTeam(req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	team, err = s.teamService.CreateTeam(ctx, team)
	switch {
	case err == nil:
	case errors.Is(err, model.ErrAlreadyExists):
		message := fmt.Sprintf("%s already exists", req.TeamName)
		ctx.JSON(http.StatusBadRequest, errResponse{Error: errData{Code: "TEAM_EXISTS", Message: message}})
		return
	default:
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, map[string]interface{}{"team": toApiTeam(team)})
}

func (s *Server) getAndValidatePostTeamAddJSONRequestBody(ctx *gin.Context) (*PostTeamAddJSONRequestBody, error) {
	var req PostTeamAddJSONRequestBody

	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, errBadRequest
	}

	return &req, nil
}

// GetTeamGet Возвращает команду с участниками по имени
func (s *Server) GetTeamGet(ctx *gin.Context, params GetTeamGetParams) {
	team, err := s.teamService.GetTeam(ctx, params.TeamName)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, toApiTeam(team))
}
