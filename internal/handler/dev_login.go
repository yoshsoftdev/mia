package handler

import (
	"mia/internal/audit"
	"mia/internal/auth"
	"mia/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DevLoginRequest struct {
	Name string `json:"name" binding:"required"`
}

type DevLoginResponse struct {
	Token string `json:"token"`
}

type DevLoginHandler struct {
	cfg         *config.Config
	auditLogger *audit.Logger
}

func NewDevLoginHandler(cfg *config.Config, auditLogger *audit.Logger) *DevLoginHandler {
	return &DevLoginHandler{
		cfg:         cfg,
		auditLogger: auditLogger,
	}
}

// DevLogin godoc
// @Summary     Dev login (DEV only)
// @Description Fast development login without password. Only available in dev environment
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       request body DevLoginRequest true "Developer name"
// @Success     200  {object}  DevLoginResponse  "Login successful"
// @Failure     400  {object}  map[string]string  "Invalid request"
// @Failure     404  {object}  map[string]string  "Not found (endpoint not available in non-dev environments)"
// @Failure     500  {object}  map[string]string  "Internal server error"
// @Router      /auth/dev-login [post]
func (h *DevLoginHandler) DevLogin(c *gin.Context) {
	// This endpoint should only exist in dev environment
	// If not dev, router should not register this route (404)
	if !h.cfg.IsDev() {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	var req DevLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Issue dev token (no password, no DB lookup)
	token, err := auth.IssueDevToken(h.cfg, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	// Must write audit log
	h.auditLogger.LogDevLogin(req.Name, c.ClientIP())

	c.JSON(http.StatusOK, DevLoginResponse{Token: token})
}

