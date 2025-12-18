// router/auth.go
package router

import (
	"freelance_market/config"
	"freelance_market/handler"
	"freelance_market/service"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(v1 *gin.RouterGroup) {
	googleCfg := config.LoadGoogleOAuthConfig()
	googleService := service.NewGoogleOAuthService(googleCfg)
	googleHandler := handler.NewGoogleOAuthHandler(googleService)

	posCfg := config.LoadPosSSOConfig()
	posService := service.NewPosSSOService(posCfg)
	posHandler := handler.NewPosSSOHandler(posService)

	auth := v1.Group("/auth")
	{
		auth.GET("/google/login", googleHandler.GoogleLogin)
		auth.GET("/google/callback", googleHandler.GoogleCallback)

		auth.POST("/sso-login", posHandler.SSOLogin)
	}
}
