package initiator

import (
	libraryroute "folderstructure/internal/glue/library"
	userroutes "folderstructure/internal/glue/user"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
)

func initRoute(grp chi.Router, handler *Handler, logger logger.Logger) {
	libraryroute.LibraryRoute(grp, handler.Library, logger)
	userroutes.UserRoute(grp, handler.User, logger, handler.TokenIssuer)
	// product.ProductRoute(grp, handler.Product, logger)
}
