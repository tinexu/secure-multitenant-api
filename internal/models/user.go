package models

import (
	"time"
)

/* definition of user struct same as database schema */
type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}
