package initiator

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/repository"
	"folderstructure/internal/repository/users"

	"folderstructure/platform/logger"

	"github.com/go-redis/redis/v8"
)

type Persistence struct {
	User repository.User
}

func initPersistence(persistencdb *persistencedb.PersistenceDB, log logger.Logger, redisClient *redis.Client) *Persistence {
	user := users.NewUsers(log, *persistencdb)

	return &Persistence{
		User: user,
	}
}
