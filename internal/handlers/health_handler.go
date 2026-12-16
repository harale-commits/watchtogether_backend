package handlers

import "github.com/gin-gonic/gin"

type Response struct {
	Message string
}

func HealthCheck(c *gin.Context) {
	c.JSON(200, Response{
		Message: "server is running fine",
	})
}
