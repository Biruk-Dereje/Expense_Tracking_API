package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	librarystorage "folderstructure/internal/storage/libraries"
	productstorage "folderstructure/internal/storage/products"
	refreshsessionstorage "folderstructure/internal/storage/refreshsessions"
	userstorage "folderstructure/internal/storage/users"

	"folderstructure/platform/logger"

	redisStore "folderstructure/internal/storage/redis"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
<<<<<<< HEAD
	User  storage.User
	Redis storage.Redis
}

func initPersistence(persistencdb *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	user := users.NewUsers(log, *persistencdb)
	redis := redisStore.NewRedisStore(redisClient, log)

	return &Persistence{
		User:  user,
		Redis: redis,
=======
	Product        storage.Product
	Library        storage.Library
	User           storage.UserInterface
	RefreshSession storage.RefreshSessionInterface
}

func initPersistence(persistenceDB *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	product := productstorage.NewProduct(log, *persistenceDB)
	library := librarystorage.NewLibrary(*persistenceDB)
	user := userstorage.NewUserStorageImplement(*persistenceDB)
	refreshSession := refreshsessionstorage.NewRedisRefreshSessionStorage(redisClient)
	// log.Info(context.Background(), "Product persistence initialized")

	return &Persistence{
		Product:        product,
		Library:        library,
		User:           user,
		RefreshSession: refreshSession,
>>>>>>> 3a2f46b (feat: Implement refresh token functionality and user listing with pagination)
	}
}
