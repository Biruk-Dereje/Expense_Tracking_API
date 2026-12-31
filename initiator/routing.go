package initiator

import (
	categoryroute "folderstructure/internal/glue/category"
	libraryroute "folderstructure/internal/glue/library"
	reportroute "folderstructure/internal/glue/report"
	transactionroute "folderstructure/internal/glue/transaction"
	userroutes "folderstructure/internal/glue/user"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"

	"github.com/go-chi/chi/v5"
)

func initRoute(grp chi.Router, handler *Handler, logger logger.Logger, authManager *utils.Manager) {
	libraryroute.LibraryRoute(grp, handler.Library, logger)
	userroutes.UserRoute(grp, handler.User, logger, authManager)
	categoryroute.CategoryRoute(grp, handler.Category, logger, authManager)
	transactionroute.TransactionRoute(grp, handler.Transaction, logger, authManager)
	reportroute.ReportRoute(grp, handler.Report, logger, authManager)
	// product.ProductRoute(grp, handler.Product, logger)
}
