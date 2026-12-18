package initiator

import (
	"folderstructure/internal/auth"
	"folderstructure/internal/handler"
	libraryhandler "folderstructure/internal/handler/library"
	"folderstructure/internal/handler/todo"
	userhandler "folderstructure/internal/handler/user"
	"folderstructure/platform/logger"
)

type Handler struct {
	Product handler.ProductINT
	Library handler.LibraryINT
	Todo    handler.TodoHandlerInterface
	User    handler.User
	Auth    *auth.Manager
}

func initHandler(service Service, log logger.Logger, authManager *auth.Manager) (*Handler, error) {
	// product := product.NewProduct(log, service.Product)

	library := libraryhandler.NewLibrary(log, service.Library)
	todo_handler := todo.NewTodo(log, service.Todo)
	user := userhandler.NewUserHandler(log, service.User, authManager)
	return &Handler{
		// Product: product,
		Library: library,
		Todo:    todo_handler,
		User:    user,
		Auth:    authManager,
	}, nil
}
