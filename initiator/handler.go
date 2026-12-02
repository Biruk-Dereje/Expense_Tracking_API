
package initiator

import (
	producthandler "folderstructure/internal/handler/product"
	"folderstructure/platform/logger"
)

type Handler struct {
	Product *producthandler.Handler
}

func initHandler(service *Service, log logger.Logger) *Handler {
	product := producthandler.Initialize(service.Product)

	return &Handler{
		Product: product,
	}
}
