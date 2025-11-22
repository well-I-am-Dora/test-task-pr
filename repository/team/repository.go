package team

import "github.com/jmoiron/sqlx"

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
