package initiator

import (
	"folderstructure/internal/service"
	categoryservice "folderstructure/internal/service/category"
	libraryservice "folderstructure/internal/service/library"
	productservice "folderstructure/internal/service/product"
	reportservice "folderstructure/internal/service/report"
	"folderstructure/internal/service/todo"
	transactionservice "folderstructure/internal/service/transaction"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"
	"time"
)

type Service struct {
	Product     service.Product
	Library     service.Library
	Todo        service.Todo
	User        service.User
	Category    service.Category
	Transaction service.Transaction
	Report      service.Report
}

func initService(persistence *Persistence, log logger.Logger, pool WorkerPool, authManager *utils.Manager, refreshTTL time.Duration) *Service {
	product := productservice.NewProduct(log, persistence.Product)
	library := libraryservice.NewLibrary(persistence.Library)
	todoService := todo.NewTodoImp()
	userService := userservice.NewUserService(persistence.User, persistence.RefreshSession, authManager, refreshTTL)
	category := categoryservice.NewCategoryService(persistence.Category)
	transaction := transactionservice.NewTransactionService(persistence.Transaction)
	reportManager := reportservice.NewManager()
	reportservice := reportservice.NewReportService(reportManager, transaction, pool.Pool)

	// user := user.NewUser(log, persistence.User, persistence.Redis)
	return &Service{
		Product:     product,
		Library:     library,
		Todo:        todoService,
		User:        userService,
		Category:    category,
		Transaction: transaction,
		Report:      reportservice,
	}
}
