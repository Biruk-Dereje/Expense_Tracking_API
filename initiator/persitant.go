package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	librarystorage "folderstructure/internal/storage/libraries"
	productstorage "folderstructure/internal/storage/products"
	userstorage "folderstructure/internal/storage/users"

	"folderstructure/platform/logger"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
	Product storage.Product
	Library storage.Library
	User    storage.UserInterface
}

func initPersistence(persistenceDB *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	product := productstorage.NewProduct(log, *persistenceDB)
	library := librarystorage.NewLibrary(*persistenceDB)
	user := userstorage.NewUserStorageImplement(*persistenceDB)
	// log.Info(context.Background(), "Product persistence initialized")

	return &Persistence{
		Product: product,
		Library: library,
		User:    user,
	}
}
