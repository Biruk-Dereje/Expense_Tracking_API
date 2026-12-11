package initiator

import (
	"folderstructure/internal/service"
	libraryservice "folderstructure/internal/service/library"
	productservice "folderstructure/internal/service/product"
	"folderstructure/internal/service/todo"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"
)

type Service struct {
	Product service.Product
	Library service.Library
	Todo    service.TodoInterface
	User    service.User
}

func initService(persistence *Persistence, log logger.Logger, pool WorkerPool) *Service {
	product := productservice.NewProduct(log, persistence.Product)
	library := libraryservice.NewLibrary(persistence.Library)
	todoService := todo.NewTodoImp()
	userService := userservice.NewUserService(persistence.User)

	user := user.NewUser(log, persistence.User,persistence.Redis)
	return &Service{
		Product: product,
		Library: library,
		Todo:    todoService,
		User:    userService,
	}
}
