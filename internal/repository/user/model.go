package user

import (
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
)

// User - модель пользователя
type User struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	IsActive bool   `db:"is_active"`
	TeamName string `db:"team_name"`
}

func toModel(in *User) *model.User {
	return &model.User{
		ID:       model.UserID(in.ID),
		Name:     in.Name,
		IsActive: in.IsActive,
		TeamName: in.TeamName,
	}
}

func toModels(in []*User) []*model.User {
	return lo.Map(
		in,
		func(item *User, index int) *model.User {
			return toModel(item)
		},
	)
}
