package user

import "github.com/jmoiron/sqlx"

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
