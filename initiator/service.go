package initiator

import (
	"folderstructure/internal/auth"
	"folderstructure/internal/service"
	libraryservice "folderstructure/internal/service/library"
	productservice "folderstructure/internal/service/product"
	"folderstructure/internal/service/todo"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"
	"time"
)

type Service struct {
	Product service.Product
	Library service.Library
	Todo    service.Todo
	User    service.User
}

func initService(persistence *Persistence, log logger.Logger, pool WorkerPool, authManager *auth.Manager, refreshTTL time.Duration) *Service {
	product := productservice.NewProduct(log, persistence.Product)
	library := libraryservice.NewLibrary(persistence.Library)
	todoService := todo.NewTodoImp()
	userService := userservice.NewUserService(persistence.User, persistence.RefreshSession, authManager, refreshTTL)

	user := user.NewUser(log, persistence.User,persistence.Redis)
	return &Service{
		Product: product,
		Library: library,
		Todo:    todoService,
		User:    userService,
	}
}
