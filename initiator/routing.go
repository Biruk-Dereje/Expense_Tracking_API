package initiator

import (
	categoryroute "folderstructure/internal/glue/category"
	libraryroute "folderstructure/internal/glue/library"
	transactionroute "folderstructure/internal/glue/transaction"
	userroutes "folderstructure/internal/glue/user"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
)

func initRoute(grp chi.Router, handler *Handler, logger logger.Logger) {
	libraryroute.LibraryRoute(grp, handler.Library, logger)
	userroutes.UserRoute(grp, handler.User, logger, handler.Auth)
	categoryroute.CategoryRoute(grp, handler.Category, logger, handler.Auth)
	transactionroute.TransactionRoute(grp, handler.Transaction, logger, handler.Auth)
	// product.ProductRoute(grp, handler.Product, logger)
}
