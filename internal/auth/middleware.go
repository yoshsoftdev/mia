package auth

import (
	"mia/internal/audit"
	"mia/internal/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type contextKey string

const ClaimsKey contextKey = "claims"

func JWTMiddleware(cfg *config.Config, auditLogger *audit.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// In dev environment, allow all requests without token
		if cfg.IsDev() {
			// Create a dev claims for dev environment
			claims := &Claims{
				Type:        TokenTypeDev,
				Permissions: []string{"*"},
				Env:         "dev",
			}
			c.Set(string(ClaimsKey), claims)
			c.Next()
			return
		}

		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			auditLogger.LogPermissionDenied("", "", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			auditLogger.LogPermissionDenied("", "", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := VerifyToken(cfg, tokenString)
		if err != nil {
			auditLogger.LogPermissionDenied("", "", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Guard: Dev token used outside dev → DENY
		if claims.Type == TokenTypeDev && !cfg.IsDev() {
			auditLogger.LogPermissionDenied(claims.RegisteredClaims.Subject, "dev", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Guard: Token env must match current env (except dev tokens)
		if claims.Type == TokenTypeUser && claims.Env != string(cfg.Env) {
			auditLogger.LogPermissionDenied(claims.RegisteredClaims.Subject, "user", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		c.Set(string(ClaimsKey), claims)
		c.Next()
	}
}

func RequirePermission(permission string, cfg *config.Config, auditLogger *audit.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// In dev environment, allow all
		if cfg.IsDev() {
			c.Next()
			return
		}

		claimsInterface, exists := c.Get(string(ClaimsKey))
		if !exists {
			auditLogger.LogPermissionDenied("", "", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		claims, ok := claimsInterface.(*Claims)
		if !ok {
			auditLogger.LogPermissionDenied("", "", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Guard: Dev token used outside dev → DENY
		if claims.Type == TokenTypeDev && !cfg.IsDev() {
			auditLogger.LogPermissionDenied(claims.RegisteredClaims.Subject, "dev", string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		if !claims.HasPermission(permission) {
			actorID := claims.RegisteredClaims.Subject
			actorType := string(claims.Type)
			auditLogger.LogPermissionDenied(actorID, actorType, string(cfg.Env), c.ClientIP())
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func GetClaims(c *gin.Context) (*Claims, bool) {
	claimsInterface, exists := c.Get(string(ClaimsKey))
	if !exists {
		return nil, false
	}
	claims, ok := claimsInterface.(*Claims)
	return claims, ok
}

