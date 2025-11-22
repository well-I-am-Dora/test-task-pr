package team

import (
	"context"
	"fmt"
	"github.com/martyushova/pull-request/internal/model"
)

type Service struct {
	teamRepository teamRepository
	userRepository userRepository
}

func NewService(
	teamRepository teamRepository,
	userRepository userRepository,
) *Service {
	return &Service{
		teamRepository: teamRepository,
		userRepository: userRepository,
	}
}

// CreateTeam создает новую команду
func (s *Service) CreateTeam(ctx context.Context) (*model.Team, error) {
	return nil, nil
}

// GetTeam Возвращает команду по уникальному имени
func (s *Service) GetTeam(ctx context.Context, name string) (*model.Team, error) {
	team, err := s.teamRepository.GetTeam(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("s.teamRepository.GetTeam: %w", err)
	}

	users, err := s.userRepository.ListUsersByTeamName(ctx, team.Name)
	if err != nil {
		return nil, fmt.Errorf("s.userRepository.ListUsersByTeamName: %w", err)
	}
	team.Members = users

	return team, nil
}
