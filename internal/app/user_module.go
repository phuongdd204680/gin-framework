package app

import (
	"github.com/phuongdd204680/gin-framework/internal/handler"
	"github.com/phuongdd204680/gin-framework/internal/repository"
	"github.com/phuongdd204680/gin-framework/internal/routes"
	"github.com/phuongdd204680/gin-framework/internal/service"
)

type UserModule struct {
	routes *routes.UserRoutes
}

func NewUserModule() *UserModule {

	// Initialize repository
	userRepro := repository.NewInMemoryUserRepository()

	// Initialize service
	userService := service.NewUserService(userRepro)

	// Initialize handler
	userHandler := handler.NewUserHandler(userService)

	// Initialize routes
	userRoutes := routes.NewUserRoutes(userHandler)

	return &UserModule{
		routes: userRoutes,
	}
}

func (m *UserModule) Routes() routes.Route {
	return m.routes
}
