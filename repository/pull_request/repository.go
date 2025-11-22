package pull_request

import "github.com/jmoiron/sqlx"

// Repository репозиторий pull request'ов
type Repository struct {
	db *sqlx.DB
}

// NewRepository создает экземпляр репозитория pull request'ов
func NewRepository(
	db *sqlx.DB,
) *Repository {
	return &Repository{
		db: db,
	}
}
