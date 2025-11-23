package model

import (
	"fmt"
	"strconv"
)

type UserID int64

func NewUserIDFromString(s string) (UserID, error) {
	if len(s) < 2 {
		return 0, ErrInvalidArgument
	}

	raw, err := strconv.ParseInt(s[1:], 10, 64)
	if err != nil {
		return 0, ErrInvalidArgument
	}

	return UserID(raw), nil
}

func (u UserID) String() string {
	return fmt.Sprintf("u%d", int64(u))
}

// User модель пользователя
type User struct {
	ID       UserID
	Name     string
	IsActive bool
	TeamName string
}
