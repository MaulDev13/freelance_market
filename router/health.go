package router

import (
	"freelance_market/handler"

	"github.com/gin-gonic/gin"
)

func RegisterHealthRoutes(v1 *gin.RouterGroup) {
	// Health check endpoint
	v1.GET("/health", handler.HealthCheck)
}
