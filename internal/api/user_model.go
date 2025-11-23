package api

import "github.com/martyushova/pull-request/internal/model"

func toApiUser(in *model.User) User {
	return User{
		UserId:   in.ID.String(),
		IsActive: in.IsActive,
		TeamName: in.TeamName,
		Username: in.Name,
	}
}
