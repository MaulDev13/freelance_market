package handler

import (
	"net/http"

	"freelance_market/service"

	"github.com/gin-gonic/gin"
)

type GoogleOAuthHandler struct {
	Service *service.GoogleOAuthService
}

func NewGoogleOAuthHandler(s *service.GoogleOAuthService) *GoogleOAuthHandler {
	return &GoogleOAuthHandler{Service: s}
}

// Redirects user to Google's OAuth 2.0 consent page
func (h *GoogleOAuthHandler) GoogleLogin(c *gin.Context) {
	url := h.Service.GetLoginURL()
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// Callback endpoint for Google OAuth 2.0
func (h *GoogleOAuthHandler) GoogleCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Code not found"})
		return
	}

	userInfo, err := h.Service.HandleCallback(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Google OAuth callback received",
		"user":    userInfo,
	})
}
