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

func initHandler(service Service, log logger.Logger) (*Handler, error) {
	// product := product.NewProduct(log, service.Product)

	library := libraryhandler.NewLibrary(log, service.Library)
	todo_handler := todo.NewTodo(log, service.Todo)
	jwtConfig, err := LoadJWTConfig()
	if err != nil {
		return nil, err
	}
	authManager, err := auth.NewManager(jwtConfig.Issuer, jwtConfig.AccessTTL, jwtConfig.Secrets)
	if err != nil {
		return nil, err
	}
	user := userhandler.NewUserHandler(log, service.User, authManager)
	return &Handler{
		// Product: product,
		Library: library,
		Todo:    todo_handler,
		User:    user,
		Auth:    authManager,
	}, nil
}
