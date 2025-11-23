package api

import (
	"fmt"
	"github.com/martyushova/pull-request/internal/model"
	"github.com/samber/lo"
)

// В API модель

func toApiTeam(in *model.Team) Team {
	return Team{
		TeamName: in.Name,
		Members:  toTeamMembers(in.Members),
	}
}

func toTeamMember(in *model.User) TeamMember {
	return TeamMember{
		UserId:   in.ID.String(),
		IsActive: in.IsActive,
		Username: in.Name,
	}
}

func toTeamMembers(in []*model.User) []TeamMember {
	return lo.Map(in, func(item *model.User, index int) TeamMember {
		return toTeamMember(item)
	})
}

// В бизнес модель

func toModelTeam(in *Team) (*model.Team, error) {
	members, err := toModelUsers(in.Members, in.TeamName)
	if err != nil {
		return &model.Team{}, fmt.Errorf("s.toModelUsers %w", err)
	}

	return &model.Team{
		Name:    in.TeamName,
		Members: members,
	}, nil
}

func toModelUser(in TeamMember, teamName string) (*model.User, error) {
	userID, err := model.NewUserIDFromString(in.UserId)
	if err != nil {
		return nil, fmt.Errorf("model.NewUserIDFromString: %w", err)
	}
	return &model.User{
		ID:       userID,
		Name:     in.Username,
		IsActive: in.IsActive,
		TeamName: teamName,
	}, nil
}

func toModelUsers(in []TeamMember, teamName string) ([]*model.User, error) {
	result := make([]*model.User, 0, len(in))
	for _, m := range in {
		user, err := toModelUser(m, teamName)
		if err != nil {
			return nil, fmt.Errorf("s.toModelUser: %w", err)
		}
		result = append(result, user)
	}

	return result, nil
}
