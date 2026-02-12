package handler

import (
	"mia/internal/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TestHandler handles test endpoints for permission testing
type TestHandler struct{}

func NewTestHandler() *TestHandler {
	return &TestHandler{}
}

// TestUserRead godoc
// @Summary     Test user read permission
// @Description Test endpoint requiring mia.user.read permission
// @Tags        test
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Success     200  {object}  map[string]interface{}  "Access granted"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Failure     403  {object}  map[string]string  "Forbidden - missing permission"
// @Router      /api/test/user/read [get]
func (h *TestHandler) TestUserRead(c *gin.Context) {
	claims, _ := auth.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"message":     "access granted - user read permission",
		"permission":  "mia.user.read",
		"subject":     claims.RegisteredClaims.Subject,
		"type":        claims.Type,
		"permissions": claims.Permissions,
	})
}

// TestUserCreate godoc
// @Summary     Test user create permission
// @Description Test endpoint requiring mia.user.create permission
// @Tags        test
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Success     200  {object}  map[string]interface{}  "Access granted"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Failure     403  {object}  map[string]string  "Forbidden - missing permission"
// @Router      /api/test/user/create [post]
func (h *TestHandler) TestUserCreate(c *gin.Context) {
	claims, _ := auth.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"message":     "access granted - user create permission",
		"permission":  "mia.user.create",
		"subject":     claims.RegisteredClaims.Subject,
		"type":        claims.Type,
		"permissions": claims.Permissions,
	})
}

// TestRoleRead godoc
// @Summary     Test role read permission
// @Description Test endpoint requiring mia.role.read permission
// @Tags        test
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Success     200  {object}  map[string]interface{}  "Access granted"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Failure     403  {object}  map[string]string  "Forbidden - missing permission"
// @Router      /api/test/role/read [get]
func (h *TestHandler) TestRoleRead(c *gin.Context) {
	claims, _ := auth.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"message":     "access granted - role read permission",
		"permission":  "mia.role.read",
		"subject":     claims.RegisteredClaims.Subject,
		"type":        claims.Type,
		"permissions": claims.Permissions,
	})
}

// TestPermissionRead godoc
// @Summary     Test permission read permission
// @Description Test endpoint requiring mia.permission.read permission
// @Tags        test
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Success     200  {object}  map[string]interface{}  "Access granted"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Failure     403  {object}  map[string]string  "Forbidden - missing permission"
// @Router      /api/test/permission/read [get]
func (h *TestHandler) TestPermissionRead(c *gin.Context) {
	claims, _ := auth.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"message":     "access granted - permission read permission",
		"permission":  "mia.permission.read",
		"subject":     claims.RegisteredClaims.Subject,
		"type":        claims.Type,
		"permissions": claims.Permissions,
	})
}

// TestMe godoc
// @Summary     Get current user info
// @Description Get information about the authenticated user (no specific permission required, just auth)
// @Tags        test
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Success     200  {object}  map[string]interface{}  "User info"
// @Failure     401  {object}  map[string]string  "Unauthorized"
// @Router      /api/test/me [get]
func (h *TestHandler) TestMe(c *gin.Context) {
	claims, _ := auth.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{
		"message":     "authenticated user info",
		"subject":     claims.RegisteredClaims.Subject,
		"type":        claims.Type,
		"permissions": claims.Permissions,
		"env":         claims.Env,
	})
}
