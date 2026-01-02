package storage

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"connext/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

var (
	ErrNotFound     = errors.New("record not found")
	ErrDuplicateKey = errors.New("duplicate key")
)

// Database represents the database connection
type Database struct {
	db *sql.DB
}

// NewDatabase creates a new database connection
func NewDatabase(dbPath string) (*Database, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	database := &Database{db: db}

	// Run migrations
	if err := database.migrate(); err != nil {
		return nil, err
	}

	return database, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// migrate runs database migrations
func (d *Database) migrate() error {
	migrations := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			display_name TEXT,
			roles TEXT NOT NULL DEFAULT '["user"]',
			is_active INTEGER NOT NULL DEFAULT 1,
			mfa_enabled INTEGER NOT NULL DEFAULT 0,
			mfa_secret TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_login_at DATETIME
		)`,

		// SSH Targets table
		`CREATE TABLE IF NOT EXISTS ssh_targets (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			hostname TEXT NOT NULL,
			port INTEGER NOT NULL DEFAULT 22,
			description TEXT,
			labels TEXT DEFAULT '{}',
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// SSH Credentials table (server-specific)
		`CREATE TABLE IF NOT EXISTS ssh_credentials (
			id TEXT PRIMARY KEY,
			target_id TEXT NOT NULL,
			username TEXT NOT NULL,
			auth_type TEXT NOT NULL DEFAULT 'password',
			password TEXT,
			private_key TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (target_id) REFERENCES ssh_targets(id) ON DELETE CASCADE,
			UNIQUE(target_id, username)
		)`,

		// Global SSH Credentials table (reusable across servers)
		`CREATE TABLE IF NOT EXISTS global_credentials (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			username TEXT NOT NULL,
			auth_type TEXT NOT NULL DEFAULT 'password',
			password TEXT,
			private_key TEXT,
			description TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// SSH Sessions table (for history)
		`CREATE TABLE IF NOT EXISTS ssh_sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			username TEXT NOT NULL,
			target_id TEXT NOT NULL,
			target_name TEXT NOT NULL,
			target_host TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			ended_at DATETIME,
			bytes_sent INTEGER DEFAULT 0,
			bytes_recv INTEGER DEFAULT 0,
			recording_id TEXT
		)`,

		// Audit Events table
		`CREATE TABLE IF NOT EXISTS audit_events (
			id TEXT PRIMARY KEY,
			timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			event_type TEXT NOT NULL,
			user_id TEXT,
			username TEXT,
			ip_address TEXT,
			resource TEXT,
			action TEXT,
			target_id TEXT,
			target_name TEXT,
			status TEXT NOT NULL,
			details TEXT
		)`,

		// Roles table
		`CREATE TABLE IF NOT EXISTS roles (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			description TEXT,
			permissions TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Session Recordings table
		`CREATE TABLE IF NOT EXISTS session_recordings (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			username TEXT NOT NULL,
			target_id TEXT NOT NULL,
			target_name TEXT NOT NULL,
			target_host TEXT NOT NULL,
			started_at DATETIME NOT NULL,
			ended_at DATETIME,
			duration INTEGER DEFAULT 0,
			size INTEGER DEFAULT 0,
			event_count INTEGER DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'recording',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Recording Events table
		`CREATE TABLE IF NOT EXISTS recording_events (
			id TEXT PRIMARY KEY,
			recording_id TEXT NOT NULL,
			timestamp INTEGER NOT NULL,
			event_type TEXT NOT NULL,
			data TEXT,
			cols INTEGER,
			rows INTEGER,
			FOREIGN KEY (recording_id) REFERENCES session_recordings(id) ON DELETE CASCADE
		)`,

		// Create indexes
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)`,
		`CREATE INDEX IF NOT EXISTS idx_ssh_targets_name ON ssh_targets(name)`,
		`CREATE INDEX IF NOT EXISTS idx_ssh_sessions_user_id ON ssh_sessions(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ssh_sessions_status ON ssh_sessions(status)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_events_timestamp ON audit_events(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_events_user_id ON audit_events(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_session_recordings_user_id ON session_recordings(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_session_recordings_session_id ON session_recordings(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_recording_events_recording_id ON recording_events(recording_id)`,

		// User Groups table
		`CREATE TABLE IF NOT EXISTS user_groups (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			description TEXT,
			members TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Server Groups table
		`CREATE TABLE IF NOT EXISTS server_groups (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			description TEXT,
			servers TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Server Access table
		`CREATE TABLE IF NOT EXISTS server_access (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			user_ids TEXT NOT NULL DEFAULT '[]',
			user_group_ids TEXT NOT NULL DEFAULT '[]',
			server_ids TEXT NOT NULL DEFAULT '[]',
			server_group_ids TEXT NOT NULL DEFAULT '[]',
			can_connect INTEGER NOT NULL DEFAULT 1,
			can_upload INTEGER NOT NULL DEFAULT 0,
			can_download INTEGER NOT NULL DEFAULT 0,
			valid_from DATETIME,
			valid_until DATETIME,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Credential Groups table
		`CREATE TABLE IF NOT EXISTS credential_groups (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			description TEXT,
			credentials TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Credential Access table
		`CREATE TABLE IF NOT EXISTS credential_access (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			user_ids TEXT NOT NULL DEFAULT '[]',
			user_group_ids TEXT NOT NULL DEFAULT '[]',
			credential_ids TEXT NOT NULL DEFAULT '[]',
			global_credential_ids TEXT NOT NULL DEFAULT '[]',
			credential_group_ids TEXT NOT NULL DEFAULT '[]',
			can_use INTEGER NOT NULL DEFAULT 1,
			can_view INTEGER NOT NULL DEFAULT 1,
			can_manage INTEGER NOT NULL DEFAULT 0,
			valid_from DATETIME,
			valid_until DATETIME,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// Additional indexes
		`CREATE INDEX IF NOT EXISTS idx_user_groups_name ON user_groups(name)`,
		`CREATE INDEX IF NOT EXISTS idx_server_groups_name ON server_groups(name)`,
		`CREATE INDEX IF NOT EXISTS idx_server_access_is_active ON server_access(is_active)`,
		`CREATE INDEX IF NOT EXISTS idx_credential_groups_name ON credential_groups(name)`,
		`CREATE INDEX IF NOT EXISTS idx_credential_access_is_active ON credential_access(is_active)`,
	}

	for _, migration := range migrations {
		if _, err := d.db.Exec(migration); err != nil {
			return err
		}
	}

	return nil
}

// GetDB returns the underlying database connection
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// Transaction executes a function within a transaction
func (d *Database) Transaction(fn func(*sql.Tx) error) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Helper function to convert time to string
func timeToString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// Helper function to parse time from string
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// Helper to convert sql.NullString
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// Helper to get string from sql.NullString
func getString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// Helper to convert sql.NullTime
func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}

// Helper to get time from sql.NullTime
func getTime(nt sql.NullTime) time.Time {
	if nt.Valid {
		return nt.Time
	}
	return time.Time{}
}

// Placeholder for models reference
var _ = models.User{}
