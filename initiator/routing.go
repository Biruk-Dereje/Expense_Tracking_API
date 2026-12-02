package initiator

import (
	"folderstructure/internal/glue/mainroute"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
)

func initRoute(
	grp chi.Router,
	handler *Handler,
	module *Service,
	logger logger.Logger,
) {
	mainroute.RegisterRoutes(grp, handler.Product)
}
