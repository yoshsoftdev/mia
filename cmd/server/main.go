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
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "mia/docs" // Swagger documentation
)

// @title           MIA - Management Identity & Access API
// @version         1.0
// @description     Identity & Access Management service API documentation
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@mia.local

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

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
	testHandler := handler.NewTestHandler()

	// Setup router
	router := gin.Default()

	// Swagger documentation endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check endpoint (no auth required)
	// @Summary     Health check
	// @Description Check if the service is running
	// @Tags        health
	// @Accept      json
	// @Produce     json
	// @Success     200  {object}  map[string]interface{}  "Service status"
	// @Router      /health [get]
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

	// Protected routes for testing permissions
	protectedGroup := router.Group("/api")
	protectedGroup.Use(auth.JWTMiddleware(cfg, auditLogger))
	{
		// Test endpoints - no specific permission (just authentication)
		testGroup := protectedGroup.Group("/test")
		{
			testGroup.GET("/me", testHandler.TestMe)
		}

		// Test endpoints - user permissions
		userTestGroup := protectedGroup.Group("/test/user")
		{
			userTestGroup.GET("/read", auth.RequirePermission("mia.user.read", cfg, auditLogger), testHandler.TestUserRead)
			userTestGroup.POST("/create", auth.RequirePermission("mia.user.create", cfg, auditLogger), testHandler.TestUserCreate)
		}

		// Test endpoints - role permissions
		roleTestGroup := protectedGroup.Group("/test/role")
		{
			roleTestGroup.GET("/read", auth.RequirePermission("mia.role.read", cfg, auditLogger), testHandler.TestRoleRead)
		}

		// Test endpoints - permission permissions
		permissionTestGroup := protectedGroup.Group("/test/permission")
		{
			permissionTestGroup.GET("/read", auth.RequirePermission("mia.permission.read", cfg, auditLogger), testHandler.TestPermissionRead)
		}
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
