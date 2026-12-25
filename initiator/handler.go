package initiator

import (
	"folderstructure/internal/handler"
	categoryhandler "folderstructure/internal/handler/category"
	libraryhandler "folderstructure/internal/handler/library"
	"folderstructure/internal/handler/todo"
	transactionhandler "folderstructure/internal/handler/transaction"
	userhandler "folderstructure/internal/handler/user"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"
)

type Handler struct {
	Product     handler.ProductINT
	Library     handler.LibraryINT
	Todo        handler.TodoHandlerInterface
	User        handler.User
	Auth        *utils.Manager
	Category    handler.CategoryHandler
	Transaction handler.TransactionHandler
}

func initHandler(service Service, log logger.Logger, authManager *utils.Manager) (*Handler, error) {
	// product := product.NewProduct(log, service.Product)

	library := libraryhandler.NewLibrary(log, service.Library)
	todo_handler := todo.NewTodo(log, service.Todo)
	user := userhandler.NewUserHandler(log, service.User, authManager)
	category := categoryhandler.NewCategoryHandler(log, service.Category)
	transaction := transactionhandler.NewTransactionHandler(log, service.Transaction)
	return &Handler{
		// Product: product,
		Library:     library,
		Todo:        todo_handler,
		User:        user,
		Auth:        authManager,
		Category:    category,
		Transaction: transaction,
	}, nil
}
