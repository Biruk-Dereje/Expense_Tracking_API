package product

import (
	"folderstructure/internal/storage"
	"folderstructure/platform/logger"
)

type Product struct {
	log     logger.Logger
	storage storage.Product
}

func NewProduct(log logger.Logger, productStorage storage.Product) *Product {
	return &Product{
		log:     log,
		storage: productStorage,
	}
}
