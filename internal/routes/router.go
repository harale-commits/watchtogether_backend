package routes

import (
	"watchtogether/internal/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoute(router *gin.Engine) {
	router.GET("/health", handlers.HealthCheck)
}
