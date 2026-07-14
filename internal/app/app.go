package app

import (
	"log"

	"github.com/phuongdd204680/gin-framework/internal/config"
	"github.com/phuongdd204680/gin-framework/internal/routes"
	"github.com/phuongdd204680/gin-framework/internal/validation"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Application struct {
	config  *config.Config
	router  *gin.Engine
	modules []Module
}

type Module interface {
	Routes() routes.Route
}

func NewApplication(cfg *config.Config) *Application {

	if err := validation.InitValidator(); err != nil {
		log.Fatalf("Validator init failed: %v", err)
	}

	loadEnv()

	r := gin.Default()

	modules := []Module{
		NewUserModule(),
	}

	routes.RegisterRoutes(r, getModuleRoutes(modules)...)

	return &Application{
		config:  cfg,
		router:  r,
		modules: modules,
	}
}

func (a *Application) Run() error {
	return a.router.Run(a.config.ServerAddress)
}

func getModuleRoutes(modules []Module) []routes.Route {
	routeList := make([]routes.Route, len(modules))
	for i, module := range modules {
		routeList[i] = module.Routes()
	}
	return routeList
}

func loadEnv() {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Println("Error loading .env file")
	}
}
