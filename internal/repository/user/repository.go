package user

import (
	"context"
	"github.com/jmoiron/sqlx"
	"github.com/martyushova/pull-request/internal/model"
	"github.com/martyushova/pull-request/internal/repository"
)

// Repository репозиторий пользователей
type Repository struct {
	db *sqlx.DB
}

// NewRepository создает экземпляр репозитория пользователей
func NewRepository(
	db *sqlx.DB,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	query := `INSERT INTO users (id, name, is_active, team_name) VALUES ($1, $2, $3, $4) RETURNING *`
	newUser := User{}
	err := r.db.QueryRowxContext(ctx, query, user.ID, user.Name, user.IsActive, user.TeamName).StructScan(&newUser)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&newUser), nil
}

func (r *Repository) UpdateIsActive(ctx context.Context, userID model.UserID, isActive bool) (*model.User, error) {
	query := `UPDATE users 
        SET is_active = $1
        WHERE id = $2
        RETURNING *`

	var user User
	err := r.db.QueryRowxContext(ctx, query, isActive, userID).StructScan(&user)

	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModel(&user), nil
}

func (r *Repository) ListUsersByTeamName(ctx context.Context, teamName string) ([]*model.User, error) {
	query := `SELECT * FROM users WHERE team_name = $1;`
	var users []*User
	err := r.db.SelectContext(ctx, &users, query, teamName)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return toModels(users), nil
}

func (r *Repository) ListMembersByUserID(ctx context.Context, userID model.UserID) ([]model.UserID, error) {
	query := `SELECT id FROM users WHERE team_name = (SELECT team_name FROM users WHERE id = $1) and is_active = TRUE;`
	var users []model.UserID
	err := r.db.SelectContext(ctx, &users, query, userID)
	if err != nil {
		return nil, repository.HandleError(err)
	}

	return users, nil
}
