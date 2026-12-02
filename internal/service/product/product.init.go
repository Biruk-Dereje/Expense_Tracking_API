package product

import "folderstructure/internal/storage/products"

func Initialize(s products.Storage) *Service {
	return NewService(s)
}
