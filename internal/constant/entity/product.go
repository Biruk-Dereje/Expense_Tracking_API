package entity

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID
	Name        string
	Description string
	Price       string
	Quantity    int32
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
