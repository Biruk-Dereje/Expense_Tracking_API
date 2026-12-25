package entity

import (
	"time"

	"github.com/google/uuid"
)

type RefreshSession struct {
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
}
