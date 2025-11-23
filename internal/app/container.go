package app

import (
	"github.com/jmoiron/sqlx"
	"github.com/martyushova/pull-request/internal/api"
	pull_request_repository "github.com/martyushova/pull-request/internal/repository/pull_request"
	team_repository "github.com/martyushova/pull-request/internal/repository/team"
	user_repository "github.com/martyushova/pull-request/internal/repository/user"
	"github.com/martyushova/pull-request/internal/service/pull_request"
	"github.com/martyushova/pull-request/internal/service/team"
	"github.com/martyushova/pull-request/internal/service/user"
)

type Container struct {
	// Server
	server *api.Server
	// Service
	teamService        *team.Service
	userService        *user.Service
	pullRequestService *pull_request.Service
	// Repository
	teamRepository        *team_repository.Repository
	userRepository        *user_repository.Repository
	pullRequestRepository *pull_request_repository.Repository
	// Other
	db *sqlx.DB
}

func NewContainer() *Container {
	c := &Container{
		db: newDB(),
	}

	return c
}

func (c *Container) GetServer() *api.Server {
	if c.server == nil {
		c.server = api.NewServer(c.getTeamService(), c.getUserService(), c.getPullRequestService())
	}

	return c.server
}

// Service

func (c *Container) getTeamService() *team.Service {
	if c.teamService == nil {
		c.teamService = team.NewService(c.getTeamRepository(), c.getUserRepository())
	}

	return c.teamService
}

func (c *Container) getUserService() *user.Service {
	if c.userService == nil {
		c.userService = user.NewService(c.getUserRepository(), c.getPullRequestRepository())
	}

	return c.userService
}

func (c *Container) getPullRequestService() *pull_request.Service {
	if c.pullRequestService == nil {
		c.pullRequestService = pull_request.NewService(c.getPullRequestRepository(), c.getUserRepository())
	}

	return c.pullRequestService
}

// Repository

func (c *Container) getTeamRepository() *team_repository.Repository {
	if c.teamRepository == nil {
		c.teamRepository = team_repository.NewRepository(c.db)
	}

	return c.teamRepository
}

func (c *Container) getUserRepository() *user_repository.Repository {
	if c.userRepository == nil {
		c.userRepository = user_repository.NewRepository(c.db)
	}

	return c.userRepository
}

func (c *Container) getPullRequestRepository() *pull_request_repository.Repository {
	if c.pullRequestRepository == nil {
		c.pullRequestRepository = pull_request_repository.NewRepository(c.db)
	}

	return c.pullRequestRepository
}
