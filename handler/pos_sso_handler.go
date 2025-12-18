package handler

import (
	"net/http"
	"strings"

	"freelance_market/service"

	"github.com/gin-gonic/gin"
)

type PosSSOHandler struct {
	Service *service.PosSSOService
}

func NewPosSSOHandler(s *service.PosSSOService) *PosSSOHandler {
	return &PosSSOHandler{Service: s}
}

type ssoLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *PosSSOHandler) SSOLogin(c *gin.Context) {
	var req ssoLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"resp_code":    400,
			"resp_message": "Body harus JSON: {username, password}",
			"data":         gin.H{},
		})
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"resp_code":    400,
			"resp_message": "Field 'username' dan 'password' wajib diisi",
			"data":         gin.H{},
		})
		return
	}

	// 1) Ambil token aplikasi (client_credentials)
	token, err := h.Service.GetSSOToken()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"resp_code":    502,
			"resp_message": "Gagal mengambil token SSO",
			"detail":       err.Error(),
			"data":         gin.H{},
		})
		return
	}

	// 2) Login user ke POS SSO
	ssoResp, status, err := h.Service.SSOLogin(token, req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"resp_code":    502,
			"resp_message": "Gagal login ke SSO",
			"detail":       err.Error(),
			"data":         gin.H{},
		})
		return
	}

	// 3) Mapping error jadi 401 (mirip Node)
	if status == 401 || status == 403 || !ssoResp.Success || len(ssoResp.Data) == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"resp_code":    401,
			"resp_message": "Username atau password salah",
			"data":         gin.H{},
		})
		return
	}

	// 4) Ambil user pertama (mirip Node: data[0])
	ssoUser := ssoResp.Data[0]

	// TODO: insertOrGetUserFromSSO(ssoUser) + issue JWT internal
	c.JSON(http.StatusOK, gin.H{
		"resp_code":    200,
		"resp_message": "Login berhasil",
		"data": gin.H{
			"sso_user": ssoUser,
		},
	})
}
