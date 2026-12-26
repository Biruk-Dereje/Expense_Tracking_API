package entity

import (
	"time"

	"github.com/google/uuid"
)

type UserListOptions struct {
	Page   int32
	Limit  int32
	Role   string
	Search string
	Sort   string
	Order  string
}

type TransactionListOptions struct {
	Page       int32
	Limit      int32
	StartDate  *time.Time
	EndDate    *time.Time
	CategoryID *uuid.UUID
	Type       string
	Sort       string
	Order      string
}

type TransactionFilter struct {
	StartDate  *time.Time
	EndDate    *time.Time
	CategoryID *uuid.UUID
	Type       string
	SortBy     string
	SortOrder  string
	PageSize   int32
	PageOffset int32
}
