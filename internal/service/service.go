package service

import (
	"context"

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

type TodoInterface interface {
	CreateTodo(ctx context.Context, arg db.CreateTodoParams) error
	UpdateTodo(ctx context.Context, arg db.UpdateTodoParams) (db.UpdateTodoRow, error)
	GetAllTodos(ctx context.Context) ([]db.GetAllTodosRow, error)
	GetTodoByID(ctx context.Context, id int32) (db.GetTodoByIDRow, error)
	SoftDeleteTodo(ctx context.Context, id int32) error
}

type User interface {
	Register(ctx context.Context, name, email, password string) (*entity.User, error)
	Login(ctx context.Context, email, password string) (*entity.User, error)
	GetAll(ctx context.Context) ([]entity.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, name, email string) (*entity.User, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
}
