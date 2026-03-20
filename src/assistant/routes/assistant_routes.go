package routes

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/leovilani/teste-tecnico/src/assistant/repository"
	"github.com/leovilani/teste-tecnico/src/assistant/usecase"
	logger "github.com/leovilani/teste-tecnico/src/assistant/utils"
	"go.uber.org/zap"
)

func InitRoutes(r *gin.RouterGroup) {
	profileRepository := repository.NewMockProfileRepository()
	transactionRepository := repository.NewMockTransactionRepository()
	agentRepository := repository.NewAgentRepository()
	getAssistantUseCase := usecase.GetAssistantUseCase(profileRepository, transactionRepository, agentRepository)

	r.GET("/v1/assistant/:userId", func(c *gin.Context) {
		customerID := c.Param("userId")

		response, err := getAssistantUseCase.Execute(c.Request.Context(), customerID)
		if err != nil {
			logger.Error("failed to execute get assistant usecase", err, zap.String("customerId", customerID))
			c.JSON(nethttp.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(nethttp.StatusOK, response)
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(nethttp.StatusOK, gin.H{"status": "ok"})
	})
}
