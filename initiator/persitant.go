package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	productstorage "folderstructure/internal/storage/products"

	"folderstructure/platform/logger"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
	Product productstorage.Storage
}

func initPersistence( persistencdb *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client,) *Persistence {
	product := productstorage.NewProducts(*persistencdb)

	return &Persistence{
		Product: product,
	}
}
