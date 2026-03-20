package main

import (
	"github.com/gin-gonic/gin"
	"github.com/leovilani/teste-tecnico/src/assistant/routes"
	logger "github.com/leovilani/teste-tecnico/src/assistant/utils"
)

func main() {
	logger.Info("starting BFA server")

	router := gin.Default()

	routes.InitRoutes(&router.RouterGroup)

	if err := router.Run(":8080"); err != nil {
		logger.Error("failed to start BFA server", err)
	}
}
