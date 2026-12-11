package todo

import (
	"context"
	"folderstructure/internal/constant/errors"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/service"
)

type TodoImp struct {
	query *db.Queries
}

func NewTodoImp() service.TodoInterface {
	return &TodoImp{}
}

func (td *TodoImp) CreateTodo(ctx context.Context, arg db.CreateTodoParams) error {
	err := td.query.CreateTodo(ctx, arg)
	if err != nil {
		return errors.BadReq
	}
	return nil
}
func (td *TodoImp) UpdateTodo(ctx context.Context, arg db.UpdateTodoParams) (db.UpdateTodoRow, error) {
	todo, error := td.query.GetTodoByID(ctx, arg.ID)
	if error != nil {
		return db.UpdateTodoRow{}, errors.BadReq
	}
	arg.Name = todo.Name + "updated"

	return td.query.UpdateTodo(ctx, arg)
}
func (td *TodoImp) GetAllTodos(ctx context.Context) ([]db.GetAllTodosRow, error) {
	return td.query.GetAllTodos(ctx)
}
func (td *TodoImp) GetTodoByID(ctx context.Context, id int32) (db.GetTodoByIDRow, error) {
	return td.query.GetTodoByID(ctx, id)
}
func (td *TodoImp) SoftDeleteTodo(ctx context.Context, id int32) error {
	return td.query.SoftDeleteTodo(ctx, id)
}
