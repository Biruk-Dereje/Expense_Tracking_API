package product

import (
	"folderstructure/internal/service"
	"folderstructure/platform/logger"
)

type Product struct {
	log     logger.Logger
	service service.Product
}

func NewProduct(log logger.Logger, service service.Product) *Product {
	return &Product{
		log:     log,
		service: service,
	}
}
