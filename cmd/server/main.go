package main

import (
	"watchtogether/internal/configs"
	"watchtogether/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	configs.InitDB()
	routes.RegisterRoute(router)

	router.Run(":8080")
}
