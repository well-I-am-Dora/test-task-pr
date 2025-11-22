package model

// User - модель пользователя
type User struct {
	ID       string
	Name     string
	IsActive bool
	TeamID   string
}
