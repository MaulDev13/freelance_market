// router/router.go
package router

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")

	// Sub-router registrations
	RegisterHealthRoutes(v1)
	RegisterAuthRoutes(v1)

	return r
}
