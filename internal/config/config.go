package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Environment string

const (
	EnvDev     Environment = "dev"
	EnvStaging Environment = "staging"
	EnvProd    Environment = "prod"
)

type Config struct {
	Env               Environment
	JWTSecret         string
	JWTExpiry         int // minutes
	DevJWTExpiry      int // minutes (for dev login)
	DBPath            string
	ServerPort        string
	DevLoginEnabled   bool
	InitSuperEmail    string
	InitSuperPassword string
}

func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	// Environment variables from OS will override .env file values
	_ = godotenv.Load()

	envStr := strings.ToLower(os.Getenv("ENV"))
	if envStr == "" {
		envStr = "dev" // default to dev
	}

	var env Environment
	switch envStr {
	case "dev":
		env = EnvDev
	case "staging":
		env = EnvStaging
	case "prod":
		env = EnvProd
	default:
		return nil, fmt.Errorf("invalid ENV: %s (must be dev, staging, or prod)", envStr)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if env == EnvProd {
			return nil, fmt.Errorf("JWT_SECRET must be set in production")
		}
		jwtSecret = "dev-secret-change-in-production" // default for dev
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "mia.db"
	}

	serverPort := os.Getenv("PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Initialize super admin credentials
	initSuperEmail := os.Getenv("MIA_INIT_SUPER_EMAIL")
	initSuperPassword := os.Getenv("MIA_INIT_SUPER_PASSWORD")

	// In dev, use defaults if not provided
	if env == EnvDev {
		if initSuperEmail == "" {
			initSuperEmail = "admin@local"
		}
		if initSuperPassword == "" {
			initSuperPassword = "admin123"
		}
	}

	cfg := &Config{
		Env:               env,
		JWTSecret:         jwtSecret,
		JWTExpiry:         60 * 24, // 24 hours default
		DevJWTExpiry:      30,      // 30 minutes for dev login
		DBPath:            dbPath,
		ServerPort:        serverPort,
		DevLoginEnabled:   env == EnvDev,
		InitSuperEmail:    initSuperEmail,
		InitSuperPassword: initSuperPassword,
	}

	// Startup guards: fail fast
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	// Guard: If ENV=prod and dev-login enabled → panic
	if c.Env == EnvProd && c.DevLoginEnabled {
		return fmt.Errorf("FATAL: dev-login cannot be enabled in production")
	}

	return nil
}

func (c *Config) IsDev() bool {
	return c.Env == EnvDev
}

func (c *Config) IsProd() bool {
	return c.Env == EnvProd
}
