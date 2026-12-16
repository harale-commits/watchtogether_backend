package routes

import (
	"watchtogether/internal/handlers"

	"github.com/gin-gonic/gin"
)

func HealthRoute() {
	router := gin.Default()
	router.GET("/health", handlers.HealthCheck)
}
