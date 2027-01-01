package models

import (
	"time"
)

type Session struct {
	ID	string
	UserID string
	TokenHash string
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
}

