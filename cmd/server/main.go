package main

import (
	"fmt"
	"log"
	"mia/internal/audit"
	"mia/internal/auth"
	"mia/internal/config"
	"mia/internal/db"
	"mia/internal/handler"
	"mia/internal/systeminit"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set gin mode based on environment
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Initialize database
	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize system data (permissions, roles, first super admin)
	if err := systeminit.InitSystemData(database.Conn(), cfg); err != nil {
		log.Fatalf("Failed to initialize system data: %v", err)
	}

	// Initialize audit logger
	auditLogger := audit.New(database.Conn(), cfg)

	// Initialize handlers
	loginHandler := handler.NewLoginHandler(database.Conn(), cfg, auditLogger)
	devLoginHandler := handler.NewDevLoginHandler(cfg, auditLogger)

	// Setup router
	router := gin.Default()

	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "env": cfg.Env})
	})

	// Auth routes
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", loginHandler.Login)

		// Dev login endpoint - only register if in dev environment
		if cfg.IsDev() {
			authGroup.POST("/dev-login", devLoginHandler.DevLogin)
		}
	}

	// Protected routes example (for testing)
	protectedGroup := router.Group("/api")
	protectedGroup.Use(auth.JWTMiddleware(cfg, auditLogger))
	{
		// Example protected endpoint requiring permission
		protectedGroup.GET("/example", auth.RequirePermission("example.read", cfg, auditLogger), func(c *gin.Context) {
			claims, _ := auth.GetClaims(c)
			c.JSON(200, gin.H{
				"message": "access granted",
				"subject": claims.RegisteredClaims.Subject,
				"type":    claims.Type,
			})
		})
	}

	// Start server
	port := cfg.ServerPort
	if port == "" {
		port = "8080"
	}

	fmt.Printf("MIA server starting on port %s (env: %s)\n", port, cfg.Env)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

