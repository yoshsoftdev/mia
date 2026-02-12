# MIA - Management Identity & Access

Phase 1 implementation of an Identity & Access Management service.

## Features

- **Environment-aware**: Supports `dev`, `staging`, and `prod` environments
- **Standard Login**: Email/password authentication with JWT tokens
- **Dev Login**: Fast development login (dev environment only)
- **RBAC**: Role-based access control with permissions
- **Audit Logging**: Minimal audit logging for security events
- **Fail-fast Guards**: Startup validation to prevent misconfigurations

## Tech Stack

- **Language**: Go
- **Framework**: Gin
- **Database**: SQLite
- **Auth**: JWT (HMAC/HS256)

## Setup

1. Install dependencies:
```bash
go mod tidy
```

2. Create a `.env` file (or use environment variables):
```bash
cp env-example .env
# Edit .env with your configuration
```

Or set environment variables directly:
```bash
export ENV=dev                    # dev, staging, or prod
export JWT_SECRET=your-secret     # Required in prod
export DB_PATH=mia.db             # Optional, defaults to mia.db
export PORT=8080                   # Optional, defaults to 8080

# System initialization (first run only)
export MIA_INIT_SUPER_EMAIL=admin@example.com      # Required in staging/prod
export MIA_INIT_SUPER_PASSWORD=secure-password     # Required in staging/prod
```

**Note**: The program automatically loads `.env` file if it exists. Environment variables from the OS will override values from `.env` file.

### System Initialization

On first run (when database is empty), MIA automatically:

1. Creates internal MIA permissions:
   - `mia.user.read`, `mia.user.create`, `mia.user.update`, `mia.user.assign_role`
   - `mia.role.read`, `mia.role.create`, `mia.role.assign_permission`
   - `mia.permission.read`

2. Creates `super_admin` role with all permissions

3. Creates the first super admin user

**Environment-specific behavior:**

- **DEV**: Uses default credentials (`admin@local` / `admin123`) if not provided
- **STAGING/PROD**: Requires `MIA_INIT_SUPER_EMAIL` and `MIA_INIT_SUPER_PASSWORD`
- **Security**: In production, if `MIA_INIT_SUPER_PASSWORD` remains set after initialization, the server will panic (fail-closed principle)

**Important**: After first initialization, remove `MIA_INIT_SUPER_PASSWORD` from your environment in production!

3. Install Swagger CLI tool (first time only):
```bash
# Install swag CLI tool
go install github.com/swaggo/swag/cmd/swag@latest

# Add GOPATH/bin to your PATH (add to ~/.zshrc or ~/.bashrc)
export PATH=$PATH:$(go env GOPATH)/bin

# Or use the Makefile command:
make install-swag
```

4. Generate Swagger documentation:
```bash
make swagger
# or manually: swag init -g cmd/server/main.go -o docs
```

**Troubleshooting**: If you get "command not found: swag", make sure:
- You've installed swag: `go install github.com/swaggo/swag/cmd/swag@latest`
- GOPATH/bin is in your PATH: `export PATH=$PATH:$(go env GOPATH)/bin`
- Restart your terminal after adding to PATH

5. Run the server:
```bash
go run cmd/server/main.go
```

6. Access Swagger UI:
```
http://localhost:8080/swagger/index.html
```

## API Documentation

Interactive API documentation is available via Swagger UI:

- **Swagger UI**: `http://localhost:8080/swagger/index.html`
- **Swagger JSON**: `http://localhost:8080/swagger/doc.json`

To regenerate Swagger documentation after making changes:
```bash
make swagger
```

## API Endpoints

### Authentication

#### POST /auth/login
Standard user login with email and password.

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### POST /auth/dev-login (DEV only)
Fast development login without password. Only available when `ENV=dev`.

**Request:**
```json
{
  "name": "developer"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Protected Endpoints

All protected endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <token>
```

#### Test Endpoints (for permission testing)

These endpoints are provided to test the permission system:

**Authentication only (no specific permission):**
- `GET /api/test/me` - Get current authenticated user info

**User permissions:**
- `GET /api/test/user/read` - Requires `mia.user.read` permission
- `POST /api/test/user/create` - Requires `mia.user.create` permission

**Role permissions:**
- `GET /api/test/role/read` - Requires `mia.role.read` permission

**Permission permissions:**
- `GET /api/test/permission/read` - Requires `mia.permission.read` permission

**Note**: The super_admin role created during initialization has all these permissions, so you can test with the initial super admin user.

## Database Schema

The database is automatically created and migrated on startup using a migration system. Migration files are stored in `internal/db/migrations/` and are versioned (e.g., `001_initial_schema.sql`).

Tables:

- `users`: User accounts with email and password hash
- `roles`: Role definitions
- `permissions`: Permission definitions
- `user_roles`: User-role assignments
- `role_permissions`: Role-permission assignments
- `audit_logs`: Security event logs
- `schema_migrations`: Tracks applied migrations

### Adding New Migrations

To add a new migration:

1. Create a new SQL file in `internal/db/migrations/` with format: `NNN_description.sql` (e.g., `002_add_user_profile.sql`)
2. The migration system will automatically detect and apply it on next startup
3. Migrations are applied in version order and tracked in `schema_migrations` table

## Security Features

1. **Environment Guards**: Dev login endpoint only exists in dev environment
2. **Token Validation**: JWT tokens are validated for signature, expiration, and environment match
3. **Permission Checks**: All protected endpoints require specific permissions
4. **Audit Logging**: All authentication and authorization events are logged
5. **Fail-fast**: Server panics on startup if misconfigured (e.g., dev-login in prod)
6. **Secure Initialization**: First-run initialization is transactional, idempotent, and production-safe
7. **Credential Protection**: In production, server panics if init credentials remain after initialization

## Development

### Testing Permissions

After initialization, you can test permissions using the test endpoints:

1. **Login as super admin** (created during initialization):
```bash
# Using standard login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@local","password":"admin123"}'

# Response contains JWT token
```

2. **Test endpoints with token**:
```bash
# Test user read permission
curl -X GET http://localhost:8080/api/test/user/read \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# Test user create permission
curl -X POST http://localhost:8080/api/test/user/create \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# Test role read permission
curl -X GET http://localhost:8080/api/test/role/read \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# Test permission read permission
curl -X GET http://localhost:8080/api/test/permission/read \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# Get current user info (no specific permission needed)
curl -X GET http://localhost:8080/api/test/me \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

3. **Test permission denial**:
   - Create a user without permissions
   - Try accessing protected endpoints
   - Should receive 403 Forbidden

### Creating a Test User

You can create a test user directly in SQLite:

```sql
-- Create a user
INSERT INTO users (email, password_hash, is_active, token_version) 
VALUES ('test@example.com', '$2a$10$...', 1, 0);

-- Create a role
INSERT INTO roles (name) VALUES ('admin');

-- Create a permission
INSERT INTO permissions (code, service, description) 
VALUES ('example.read', 'example', 'Read example resource');

-- Assign role to user
INSERT INTO user_roles (user_id, role_id) VALUES (1, 1);

-- Assign permission to role
INSERT INTO role_permissions (role_id, permission_id) VALUES (1, 1);
```

Note: Use `bcrypt` to generate password hashes. Example:
```go
import "golang.org/x/crypto/bcrypt"
hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
```

## Project Structure

```
mia/
├── cmd/
│   └── server/          # Main server entry point
├── internal/
│   ├── auth/            # JWT and middleware
│   ├── handler/         # HTTP handlers
│   ├── audit/           # Audit logging
│   ├── db/              # Database setup
│   └── config/          # Configuration management
└── go.mod
```

## License

Internal use only.

