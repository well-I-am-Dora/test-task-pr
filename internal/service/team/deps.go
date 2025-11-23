package team

import (
	"context"
	"github.com/martyushova/pull-request/internal/model"
)

type teamRepository interface {
	GetTeam(ctx context.Context, name string) (*model.Team, error)
	CreateTeam(ctx context.Context, team *model.Team) (*model.Team, error)
}

type userRepository interface {
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	ListUsersByTeamName(ctx context.Context, name string) ([]*model.User, error)
}
