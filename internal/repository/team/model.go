package team

import (
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
	//"github.com/samber/lo"
)

// Team - модель команды
type Team struct {
	Name string `db:"name"`
}

func toModel(in *Team) *model.Team {
	return &model.Team{
		Name: in.Name,
	}
}

func toModels(in []*Team) []*model.Team {
	return lo.Map(
		in,
		func(item *Team, index int) *model.Team {
			return toModel(item)
		},
	)
}
