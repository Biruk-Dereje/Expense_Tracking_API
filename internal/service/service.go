package service

import (
	"context"
	"time"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"

	"github.com/google/uuid"
)

type Product interface {
	Create(ctx context.Context, p *entity.Product) error
	GetAll(ctx context.Context) ([]entity.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	Update(ctx context.Context, p *entity.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Todo interface {
	CreateTodo(ctx context.Context, arg db.CreateTodoParams) error
	UpdateTodo(ctx context.Context, arg db.UpdateTodoParams) (db.UpdateTodoRow, error)
	GetAllTodos(ctx context.Context) ([]db.GetAllTodosRow, error)
	GetTodoByID(ctx context.Context, id int32) (db.GetTodoByIDRow, error)
	SoftDeleteTodo(ctx context.Context, id int32) error
}

type User interface {
	Register(ctx context.Context, name, email, password string) (*entity.User, error)
	Login(ctx context.Context, email, password string) (*entity.User, error)
	GetAll(ctx context.Context, options entity.UserListOptions) ([]entity.User, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, name, email string) (*entity.User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)
	Refresh(ctx context.Context, refreshToken string) (*entity.AuthTokens, error)
	Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error
}
type Category interface {
	Create(ctx context.Context, userID uuid.UUID, name, description string) (*entity.Category, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Category, error)
	GetByID(ctx context.Context, userID, categoryID uuid.UUID) (*entity.Category, error)
	Update(ctx context.Context, userID, categoryID uuid.UUID, name, description string) (*entity.Category, error)
	SoftDelete(ctx context.Context, userID, categoryID uuid.UUID) error
}
type Transaction interface {
	Create(ctx context.Context, userID uuid.UUID, transaction *entity.Transaction) (*entity.Transaction, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]entity.Transaction, error)
	GetByID(ctx context.Context, userID, transactionID uuid.UUID) (*entity.Transaction, error)
	Update(ctx context.Context, userID, transactionID uuid.UUID, transaction *entity.Transaction) (*entity.Transaction, error)
	Filter(ctx context.Context, userID uuid.UUID, options entity.TransactionListOptions) ([]entity.Transaction, int64, error)
	GetSummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) (*entity.TransactionSummary, error)
	GetDailySummary(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time) ([]entity.DailyTransactionSummary, error)
}

type Report interface {
	GenerateFinancialReport(userID uuid.UUID, startDate time.Time, endDate time.Time) (*entity.FinancialReportJob, error)
	GetJob(jobID uuid.UUID, userID uuid.UUID) (*entity.FinancialReportJob, error)
}

// type UserListOptions struct {
// 	Page   int32
// 	Limit  int32
// 	Role   string
// 	Search string
// 	Sort   string
// 	Order  string
// }
// type TransactionListOptions struct {
// 	Page       int32
// 	Limit      int32
// 	StartDate  *time.Time
// 	EndDate    *time.Time
// 	CategoryID *uuid.UUID
// 	Type       string
// 	Sort       string
// 	Order      string
// }
