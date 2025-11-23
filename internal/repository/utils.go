package repository

import (
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"github.com/martyushova/pull-request/internal/model"
)

func HandleError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return model.ErrNotFound
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			return model.ErrAlreadyExists
		case "23503":
			return model.ErrNotFound
		}
	}

	return err
}
