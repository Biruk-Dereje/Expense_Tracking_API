package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	category "folderstructure/internal/storage/category"
	librarystorage "folderstructure/internal/storage/libraries"
	productstorage "folderstructure/internal/storage/products"
	refreshsessionstorage "folderstructure/internal/storage/refreshsessions"
	"folderstructure/internal/storage/transaction"
	userstorage "folderstructure/internal/storage/users"

	"folderstructure/platform/logger"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
	Product        storage.Product
	Library        storage.Library
	User           storage.UserInterface
	RefreshSession storage.RefreshSessionInterface
	Category       storage.CategoryInterface
	Transaction    storage.TransactionInterface
}

func initPersistence(persistenceDB *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	product := productstorage.NewProduct(log, *persistenceDB)
	library := librarystorage.NewLibrary(*persistenceDB)
	user := userstorage.NewUserStorageImplement(*persistenceDB)
	refreshSession := refreshsessionstorage.NewRedisRefreshSessionStorage(redisClient)
	category := category.NewCategoryStorageImplement(*persistenceDB)
	transaction := transaction.NewTransactionStorageImplement(*persistenceDB)
	// log.Info(context.Background(), "Product persistence initialized")

	return &Persistence{
		Product:        product,
		Library:        library,
		User:           user,
		RefreshSession: refreshSession,
		Category:       category,
		Transaction:    transaction,
	}
}
