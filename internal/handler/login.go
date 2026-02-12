package handler

import (
	"database/sql"
	"mia/internal/audit"
	"mia/internal/auth"
	"mia/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type LoginHandler struct {
	db          *sql.DB
	cfg         *config.Config
	auditLogger *audit.Logger
}

func NewLoginHandler(db *sql.DB, cfg *config.Config, auditLogger *audit.Logger) *LoginHandler {
	return &LoginHandler{
		db:          db,
		cfg:         cfg,
		auditLogger: auditLogger,
	}
}

// Login godoc
// @Summary     User login
// @Description Authenticate user with email and password, returns JWT token
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       request body LoginRequest true "Login credentials"
// @Success     200  {object}  LoginResponse  "Login successful"
// @Failure     400  {object}  map[string]string  "Invalid request"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Failure     500  {object}  map[string]string  "Internal server error"
// @Router      /auth/login [post]
func (h *LoginHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Find user by email
	var userID int
	var passwordHash string
	var isActive bool
	var tokenVersion int

	err := h.db.QueryRow(
		"SELECT id, password_hash, is_active, token_version FROM users WHERE email = ?",
		req.Email,
	).Scan(&userID, &passwordHash, &isActive, &tokenVersion)

	if err == sql.ErrNoRows {
		h.auditLogger.LogLoginFailed("user", req.Email, c.ClientIP())
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	// Check if user is active
	if !isActive {
		h.auditLogger.LogLoginFailed("user", req.Email, c.ClientIP())
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		h.auditLogger.LogLoginFailed("user", req.Email, c.ClientIP())
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Get user permissions
	permissions, err := h.getUserPermissions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	// Issue JWT token
	token, err := auth.IssueUserToken(h.cfg, userID, permissions, tokenVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	h.auditLogger.LogLoginSuccess("user", req.Email, c.ClientIP())

	c.JSON(http.StatusOK, LoginResponse{Token: token})
}

func (h *LoginHandler) getUserPermissions(userID int) ([]string, error) {
	query := `
		SELECT DISTINCT p.code
		FROM permissions p
		INNER JOIN role_permissions rp ON p.id = rp.permission_id
		INNER JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ?
	`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		permissions = append(permissions, code)
	}

	return permissions, rows.Err()
}
