package team

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
)

type teamRepository interface {
	GetTeam(ctx context.Context, name string) (*model.Team, error)
}

type userRepository interface {
	ListUsersByTeamName(ctx context.Context, name string) ([]*model.User, error)
}
