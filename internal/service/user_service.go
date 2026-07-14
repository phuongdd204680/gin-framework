package service

import (
	"strings"

	"github.com/phuongdd204680/gin-framework/internal/models"
	"github.com/phuongdd204680/gin-framework/internal/repository"
	"github.com/phuongdd204680/gin-framework/internal/utils"

	"github.com/google/uuid"

	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (us *userService) GetAllUsers(search string, page int, limit int) ([]models.User, error) {
	users, err := us.repo.FindAll()
	if err != nil {
		return nil, utils.WrapError(err, "Fail to fetch users", utils.ErrCodeInternal)
	}

	var filteredUsers []models.User
	if search != "" {
		search = strings.ToLower(search)
		for _, user := range users {
			name := strings.ToLower(user.Name)
			email := strings.ToLower(user.Email)

			if strings.Contains(name, search) || strings.Contains(email, search) {
				filteredUsers = append(filteredUsers, user)
			}
		}
	} else {
		filteredUsers = users
	}

	start := (page - 1) * limit
	end := start + limit
	if start > len(filteredUsers) {
		return []models.User{}, nil
	}
	if end > len(filteredUsers) {
		end = len(filteredUsers)
	}

	filteredUsers = filteredUsers[start:end]

	return filteredUsers, nil
}

func (us *userService) CreateUser(user models.User) (models.User, error) {
	user.Email = utils.NormalizeString(user.Email)

	if _, exist := us.repo.FindByEmail(user.Email); exist {
		return models.User{}, utils.NewError("Email already exists", utils.ErrCodeConflict)
	}

	user.UUID = uuid.New().String()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, utils.WrapError(err, "Failed to hash password", utils.ErrCodeInternal)
	}
	user.Password = string(hashedPassword)

	if err := us.repo.Create(user); err != nil {
		return models.User{}, utils.WrapError(err, "Failed to create user", utils.ErrCodeInternal)
	}

	return user, nil
}

func (us *userService) GetUserByUUID(uuid string) (models.User, error) {
	user, found := us.repo.FindUUID(uuid)
	if !found {
		return models.User{}, utils.NewError("User not found", utils.ErrCodeNotFound)
	}
	return user, nil
}

func (us *userService) UpdateUser(uuid string, updatedUser models.User) (models.User, error) {
	updatedUser.Email = utils.NormalizeString(updatedUser.Email)

	if u, exist := us.repo.FindByEmail(updatedUser.Email); exist && u.UUID != uuid {
		return models.User{}, utils.NewError("Email already exists", utils.ErrCodeConflict)
	}

	currentUser, found := us.repo.FindUUID(uuid)
	if !found {
		return models.User{}, utils.NewError("User not found", utils.ErrCodeNotFound)
	}

	currentUser.Name = updatedUser.Name
	currentUser.Email = updatedUser.Email
	currentUser.Age = updatedUser.Age
	currentUser.Status = updatedUser.Status
	currentUser.Level = updatedUser.Level

	if updatedUser.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(updatedUser.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.User{}, utils.WrapError(err, "Failed to hash password", utils.ErrCodeInternal)
		}
		currentUser.Password = string(hashedPassword)
	}

	if err := us.repo.Update(uuid, currentUser); err != nil {
		return models.User{}, utils.WrapError(err, "Failed to update user", utils.ErrCodeInternal)
	}

	return currentUser, nil
}

func (us *userService) DeleteUser(uuid string) error {
	if err := us.repo.Delete(uuid); err != nil {
		return utils.WrapError(err, "Failed to delete user", utils.ErrCodeInternal)
	}
	return nil
}
