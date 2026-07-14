package service

import "github.com/phuongdd204680/gin-framework/internal/models"

type UserService interface {
	GetAllUsers(search string, page int, limit int) ([]models.User, error)
	CreateUser(user models.User) (models.User, error)
	GetUserByUUID(uuid string) (models.User, error)
	UpdateUser(uuid string, user models.User) (models.User, error)
	DeleteUser(uuid string) error
}
