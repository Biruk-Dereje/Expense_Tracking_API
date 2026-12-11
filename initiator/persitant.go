package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"
	librarystorage "folderstructure/internal/storage/libraries"
	productstorage "folderstructure/internal/storage/products"
	userstorage "folderstructure/internal/storage/users"

	"folderstructure/platform/logger"

	redisStore "folderstructure/internal/storage/redis"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
	User  storage.User
	Redis storage.Redis
}

func initPersistence(persistencdb *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	user := users.NewUsers(log, *persistencdb)
	redis := redisStore.NewRedisStore(redisClient, log)

	return &Persistence{
		User:  user,
		Redis: redis,
	}
}
