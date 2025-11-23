package api

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/martyushova/pull-request/internal/model"
	"net/http"
)

type errData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errResponse struct {
	Error errData `json:"error"`
}

var (
	errBadRequest = errors.New("bad request")
)

var (
	notFoundResponse       = errResponse{Error: errData{Code: "NOT_FOUND", Message: "resource not found"}}
	badRequestResponse     = errResponse{Error: errData{Code: "BAD_REQUEST", Message: "bad request"}}
	statusConflictResponse = errResponse{Error: errData{Code: "CONFLICT", Message: "conflict"}}
)

func handleError(ctx *gin.Context, err error) {
	switch {
	// Ошибки хендлеров
	case errors.Is(err, errBadRequest):
		ctx.JSON(http.StatusBadRequest, badRequestResponse)
	// Бизнес ошибки
	case errors.Is(err, model.ErrNotFound):
		ctx.JSON(http.StatusNotFound, notFoundResponse)
	case errors.Is(err, model.ErrInvalidArgument):
		ctx.JSON(http.StatusBadRequest, badRequestResponse)
	case errors.Is(err, model.ErrAlreadyExists):
		ctx.JSON(http.StatusConflict, statusConflictResponse)
	default:
		ctx.JSON(http.StatusInternalServerError, errResponse{Error: errData{Code: "INTERNAL_SERVER_ERROR", Message: err.Error()}})
	}
}
