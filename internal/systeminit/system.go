package systeminit

import (
	"database/sql"
	"fmt"
	"mia/internal/config"
	"os"

	"golang.org/x/crypto/bcrypt"
)

// initSystemData initializes the system with default data on first run.
// This function is production-safe and idempotent.
// It only runs when the users table is empty.
func InitSystemData(db *sql.DB, cfg *config.Config) error {
	// Check if users table is empty
	userCount, err := getUserCount(db)
	if err != nil {
		return fmt.Errorf("failed to check user count: %w", err)
	}

	// If users exist, skip initialization
	if userCount > 0 {
		// Security check: In prod, if credentials are still set after init, panic
		if cfg.IsProd() {
			if os.Getenv("MIA_INIT_SUPER_PASSWORD") != "" {
				return fmt.Errorf("FATAL: MIA_INIT_SUPER_PASSWORD is still set in production after initialization. This is a security risk. Remove it immediately")
			}
		}
		return nil // Already initialized, nothing to do
	}

	// Validate credentials based on environment
	email, password, err := validateInitCredentials(cfg)
	if err != nil {
		return fmt.Errorf("invalid initialization credentials: %w", err)
	}

	// Begin transaction - all operations must succeed or rollback
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Step 1: Create internal MIA permissions
	if err := createInternalPermissions(tx); err != nil {
		return fmt.Errorf("failed to create permissions: %w", err)
	}

	// Step 2: Create super_admin role
	roleID, err := createSuperAdminRole(tx)
	if err != nil {
		return fmt.Errorf("failed to create super_admin role: %w", err)
	}

	// Step 3: Assign all permissions to super_admin role
	if err := assignPermissionsToRole(tx, roleID); err != nil {
		return fmt.Errorf("failed to assign permissions to role: %w", err)
	}

	// Step 4: Create super admin user
	userID, err := createSuperAdminUser(tx, email, password)
	if err != nil {
		return fmt.Errorf("failed to create super admin user: %w", err)
	}

	// Step 5: Assign super_admin role to user
	if err := assignRoleToUser(tx, userID, roleID); err != nil {
		return fmt.Errorf("failed to assign role to user: %w", err)
	}

	// Step 6: Insert audit log
	if err := logInitialization(tx, email, cfg); err != nil {
		return fmt.Errorf("failed to log initialization: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func getUserCount(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	return count, err
}

func validateInitCredentials(cfg *config.Config) (string, string, error) {
	email := cfg.InitSuperEmail
	password := cfg.InitSuperPassword

	// In staging or prod, both must be provided
	if !cfg.IsDev() {
		if email == "" {
			return "", "", fmt.Errorf("MIA_INIT_SUPER_EMAIL is required in %s environment", cfg.Env)
		}
		if password == "" {
			return "", "", fmt.Errorf("MIA_INIT_SUPER_PASSWORD is required in %s environment", cfg.Env)
		}
	}

	// In dev, use defaults if not provided (already set in config)
	if cfg.IsDev() {
		if email == "" {
			email = "admin@local"
		}
		if password == "" {
			password = "admin123"
		}
	}

	return email, password, nil
}

// Internal MIA permissions to create
var internalPermissions = []struct {
	code        string
	service     string
	description string
}{
	{"mia.user.read", "mia", "Read user information"},
	{"mia.user.create", "mia", "Create new users"},
	{"mia.user.update", "mia", "Update user information"},
	{"mia.user.assign_role", "mia", "Assign roles to users"},
	{"mia.role.read", "mia", "Read role information"},
	{"mia.role.create", "mia", "Create new roles"},
	{"mia.role.assign_permission", "mia", "Assign permissions to roles"},
	{"mia.permission.read", "mia", "Read permission information"},
}

func createInternalPermissions(tx *sql.Tx) error {
	for _, perm := range internalPermissions {
		// Insert only if not exists (idempotent)
		_, err := tx.Exec(`
			INSERT OR IGNORE INTO permissions (code, service, description)
			VALUES (?, ?, ?)
		`, perm.code, perm.service, perm.description)
		if err != nil {
			return fmt.Errorf("failed to create permission %s: %w", perm.code, err)
		}
	}
	return nil
}

func createSuperAdminRole(tx *sql.Tx) (int64, error) {
	// Insert only if not exists (idempotent)
	_, err := tx.Exec(`
		INSERT OR IGNORE INTO roles (name)
		VALUES (?)
	`, "super_admin")
	if err != nil {
		return 0, fmt.Errorf("failed to create super_admin role: %w", err)
	}

	// Get the role ID (either newly created or existing)
	var roleID int64
	err = tx.QueryRow("SELECT id FROM roles WHERE name = ?", "super_admin").Scan(&roleID)
	if err != nil {
		return 0, fmt.Errorf("failed to get super_admin role ID: %w", err)
	}

	return roleID, nil
}

func assignPermissionsToRole(tx *sql.Tx, roleID int64) error {
	// Get all internal MIA permission IDs
	rows, err := tx.Query(`
		SELECT id FROM permissions
		WHERE code IN (
			'mia.user.read',
			'mia.user.create',
			'mia.user.update',
			'mia.user.assign_role',
			'mia.role.read',
			'mia.role.create',
			'mia.role.assign_permission',
			'mia.permission.read'
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to query permissions: %w", err)
	}
	defer rows.Close()

	var permissionIDs []int64
	for rows.Next() {
		var permID int64
		if err := rows.Scan(&permID); err != nil {
			return fmt.Errorf("failed to scan permission ID: %w", err)
		}
		permissionIDs = append(permissionIDs, permID)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating permissions: %w", err)
	}

	// Assign each permission to the role (idempotent)
	for _, permID := range permissionIDs {
		_, err := tx.Exec(`
			INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
			VALUES (?, ?)
		`, roleID, permID)
		if err != nil {
			return fmt.Errorf("failed to assign permission %d to role: %w", permID, err)
		}
	}

	return nil
}

func createSuperAdminUser(tx *sql.Tx, email, password string) (int64, error) {
	// Hash password with bcrypt (cost >= 12 for security)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	result, err := tx.Exec(`
		INSERT INTO users (email, password_hash, is_active, token_version)
		VALUES (?, ?, ?, ?)
	`, email, string(hashedPassword), true, 1)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get user ID: %w", err)
	}

	return userID, nil
}

func assignRoleToUser(tx *sql.Tx, userID, roleID int64) error {
	_, err := tx.Exec(`
		INSERT OR IGNORE INTO user_roles (user_id, role_id)
		VALUES (?, ?)
	`, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to assign role to user: %w", err)
	}
	return nil
}

func logInitialization(tx *sql.Tx, email string, cfg *config.Config) error {
	_, err := tx.Exec(`
		INSERT INTO audit_logs (action, actor_type, actor_id, env, ip)
		VALUES (?, ?, ?, ?, ?)
	`, "init_super_admin", "system", email, string(cfg.Env), "system")
	if err != nil {
		return fmt.Errorf("failed to log initialization: %w", err)
	}
	return nil
}
