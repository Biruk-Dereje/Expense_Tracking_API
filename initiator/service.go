
package initiator

import (
	"folderstructure/internal/service"
	productservice "folderstructure/internal/service/product"
	"folderstructure/platform/logger"
)

type Service struct {
	Product service.Product
}

func initService(
	persistence *Persistence,
	log logger.Logger,
	pool WorkerPool,
) *Service {
	product := productservice.Initialize(persistence.Product)

	return &Service{
		Product: product,
	}
}
