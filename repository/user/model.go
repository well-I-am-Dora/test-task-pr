package user

import (
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
)

// User - модель пользователя
type User struct {
	ID       string `db:"id"`
	Name     string `db:"name"`
	IsActive bool   `db:"is_active"`
	TeamID   string `db:"team_id"`
}

func toModel(in *User) *model.User {
	return &model.User{
		ID:       in.ID,
		Name:     in.Name,
		IsActive: in.IsActive,
		TeamID:   in.TeamID,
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
