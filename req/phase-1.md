You are a senior backend engineer and system architect.
Build Phase 1 of an Identity & Access Management service named MIA (Management Identity & Access).

This is a production-minded system, but Phase 1 must stay minimal and correct.

1️⃣ Tech Stack & Constraints

Language: Go

Web framework: net/http or gin (choose one, be consistent)

Database: SQLite

Auth: JWT (HMAC / HS256)

No UI

No external auth provider

No ORM magic beyond database/sql

2️⃣ Core Principles (VERY IMPORTANT)

Frontend must not be aware of roles or permissions

Developer experience must be fast in DEV

Production must be strict and fail-closed

All behavior is ENV-based, not user-based

Supported ENV:

ENV=dev | staging | prod

3️⃣ Phase 1 Scope (DO NOT ADD MORE)

Implement ONLY:

Environment awareness

Standard user login

Dev login (DEV only)

JWT issuance & verification

Permission-based authorization (RBAC)

Minimal audit logging

❌ Do NOT implement:

Admin UI

Policy conditions

Policy versioning

Service registry

OAuth

4️⃣ Database Schema (SQLite)

Implement migrations or auto-create tables:

users (
  id INTEGER PRIMARY KEY,
  email TEXT UNIQUE,
  password_hash TEXT,
  is_active BOOLEAN,
  token_version INTEGER,
  created_at DATETIME
);

roles (
  id INTEGER PRIMARY KEY,
  name TEXT UNIQUE
);

permissions (
  id INTEGER PRIMARY KEY,
  code TEXT UNIQUE,
  service TEXT,
  description TEXT
);

user_roles (
  user_id INTEGER,
  role_id INTEGER
);

role_permissions (
  role_id INTEGER,
  permission_id INTEGER
);

audit_logs (
  id INTEGER PRIMARY KEY,
  action TEXT,
  actor_type TEXT,
  actor_id TEXT,
  env TEXT,
  ip TEXT,
  created_at DATETIME
);

5️⃣ Authentication
Standard Login
POST /auth/login


Email + password

Check is_active

Issue JWT

JWT claim for user:

{
  "iss": "mia",
  "sub": "<user_id>",
  "type": "user",
  "permissions": ["order.read"],
  "env": "<current_env>",
  "tv": <token_version>,
  "exp": <timestamp>
}

6️⃣ Dev Login (CRITICAL DX FEATURE)
POST /auth/dev-login


Rules:

ONLY available if ENV=dev

If ENV != dev → endpoint MUST NOT EXIST (404)

No password

No user DB lookup

Short-lived token (15–60 minutes)

Must write audit log

JWT claim:

{
  "iss": "mia",
  "sub": "dev:<name>",
  "type": "dev",
  "permissions": ["*"],
  "env": "dev",
  "exp": <timestamp>
}

7️⃣ Authorization Rules (STRICT)

In microservices and MIA itself:

If ENV=dev → allow all

If ENV!=dev:

Invalid/missing token → 401

Missing permission → 403

Dev token used outside dev → DENY

Pseudo logic:

if token.Type == "dev" && ENV != "dev" {
  deny
}

if ENV == "dev" {
  allow
}

if !hasPermission(requiredPermission) {
  deny
}

8️⃣ Middleware Contract (VERY IMPORTANT)

Implement:

JWT verification middleware

Permission middleware

Error contract:

401 Unauthorized → auth failure

403 Forbidden → permission failure

Response body must be simple and generic.

9️⃣ Audit Logging (Minimal)

Log these events:

login_success

login_failed

dev_login

permission_denied

Audit logging must:

Never block request

Record env, actor, ip

🔟 Startup Guards (FAIL FAST)

At startup:

If ENV=prod and dev-login enabled → panic

If wildcard permission used in prod → panic

Better crash early than leak.

1️⃣1️⃣ Project Structure (Recommended)
mia/
├── cmd/
│   └── server/
├── internal/
│   ├── auth/
│   │   ├── jwt.go
│   │   ├── middleware.go
│   ├── handler/
│   │   ├── login.go
│   │   ├── dev_login.go
│   ├── audit/
│   ├── db/
│   └── config/
├── migrations/
└── main.go

1️⃣2️⃣ Final Instruction

Write clean, readable Go code

Prefer correctness over cleverness

Comment security-critical logic

Assume this will go to production

Start by:

Project skeleton

Config + ENV handling

Database setup

Auth flow