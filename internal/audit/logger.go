package audit

import (
	"database/sql"
	"fmt"
	"mia/internal/config"
)

type Logger struct {
	db  *sql.DB
	cfg *config.Config
}

func New(db *sql.DB, cfg *config.Config) *Logger {
	return &Logger{
		db:  db,
		cfg: cfg,
	}
}

func (l *Logger) Log(action, actorType, actorID, ip string) {
	// Never block request - run in goroutine
	go func() {
		env := string(l.cfg.Env)
		_, err := l.db.Exec(
			"INSERT INTO audit_logs (action, actor_type, actor_id, env, ip) VALUES (?, ?, ?, ?, ?)",
			action, actorType, actorID, env, ip,
		)
		if err != nil {
			// Log error but don't fail the request
			fmt.Printf("audit log error: %v\n", err)
		}
	}()
}

func (l *Logger) LogLoginSuccess(actorType, actorID, ip string) {
	l.Log("login_success", actorType, actorID, ip)
}

func (l *Logger) LogLoginFailed(actorType, actorID, ip string) {
	l.Log("login_failed", actorType, actorID, ip)
}

func (l *Logger) LogDevLogin(devName, ip string) {
	l.Log("dev_login", "dev", fmt.Sprintf("dev:%s", devName), ip)
}

func (l *Logger) LogPermissionDenied(actorID, actorType, env, ip string) {
	l.Log("permission_denied", actorType, actorID, ip)
}

