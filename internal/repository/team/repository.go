package team

import (
	"context"
	"github.com/jmoiron/sqlx"
	"github.com/martyushova/pull-request/internal/model"
	"github.com/martyushova/pull-request/internal/repository"
)

// Repository репозиторий команд
type Repository struct {
	db *sqlx.DB
}

// NewRepository создает экземпляр репозитория команд
func NewRepository(
	db *sqlx.DB,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateTeam(ctx context.Context, team *model.Team) (*model.Team, error) {
	sql := `INSERT INTO teams (name) VALUES ($1) RETURNING *;`
	newTeam := Team{}
	err := r.db.QueryRowxContext(ctx, sql, team.Name).StructScan(&newTeam)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&newTeam), nil
}

func (r *Repository) GetTeam(ctx context.Context, name string) (*model.Team, error) {
	sql := `SELECT * FROM teams WHERE name = $1;`
	team := Team{}
	err := r.db.GetContext(ctx, &team, sql, name)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&team), nil
}
