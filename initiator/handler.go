package initiator

import (
	"context"
	"os"
	"time"

	"folderstructure/internal/handler"
	libraryhandler "folderstructure/internal/handler/library"
	"folderstructure/internal/handler/todo"
	userhandler "folderstructure/internal/handler/user"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"
)

type Handler struct {
	Product     handler.ProductINT
	Library     handler.LibraryINT
	Todo        handler.TodoHandlerInterface
	User        handler.User
	TokenIssuer *userservice.TokenIssuer
}

func initHandler(service Service, log logger.Logger) *Handler {
	// product := product.NewProduct(log, service.Product)

	library := libraryhandler.NewLibrary(log, service.Library)
	todo_handler := todo.NewTodo(log, service.Todo)
	tokenIssuer, err := userservice.NewTokenIssuer(
		[]byte(os.Getenv("APPLICATION_AUTH_JWT_SECRET")),
		15*time.Minute,
	)
	if err != nil {
		log.Fatal(context.Background(), "Failed to initialize User token issuer")
	}
	user := userhandler.NewUserHandler(log, service.User, tokenIssuer)
	return &Handler{
		// Product: product,
		Library:     library,
		Todo:        todo_handler,
		User:        user,
		TokenIssuer: tokenIssuer,
	}
}
