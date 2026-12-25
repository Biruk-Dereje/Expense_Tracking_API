package products

import (
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/platform/logger"
)

type products struct {
	log           logger.Logger
	persistencedb persistencedb.PersistenceDB
}

func NewProduct(log logger.Logger, persistence persistencedb.PersistenceDB) *products {
	return &products{
		log:           log,
		persistencedb: persistence,
	}
}
