package user

import (
	"folderstructure/internal/repository"
	"folderstructure/platform/logger"
)

type User struct {
	log      logger.Logger
	userrepo repository.User
}

func NewUser(log logger.Logger,userrepo repository.User) *User {
	return &User{
		log: log,
		userrepo: userrepo,
	}
}
