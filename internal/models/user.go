package models

import (
	"time"
)

// User represents a system user
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never expose in JSON
	DisplayName  string    `json:"display_name"`
	Roles        []string  `json:"roles"`
	IsActive     bool      `json:"is_active"`
	MFAEnabled   bool      `json:"mfa_enabled"`
	MFASecret    string    `json:"-"` // Never expose in JSON
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLoginAt  time.Time `json:"last_login_at,omitempty"`
}

// Session represents an active user session
type Session struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Token        string    `json:"-"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastActivity time.Time `json:"last_activity"`
}

// SSHTarget represents an SSH server that can be accessed
type SSHTarget struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Hostname    string            `json:"hostname"`
	Port        int               `json:"port"`
	Description string            `json:"description"`
	Labels      map[string]string `json:"labels"`
	IsActive    bool              `json:"is_active"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// SSHCredential represents SSH credentials for a target
type SSHCredential struct {
	ID         string    `json:"id"`
	TargetID   string    `json:"target_id"`
	Username   string    `json:"username"`
	AuthType   string    `json:"auth_type"` // "password" or "key"
	Password   string    `json:"-"`
	PrivateKey string    `json:"-"`
	CreatedAt  time.Time `json:"created_at"`
}

// SSHSession represents an active SSH session
type SSHSession struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	TargetID    string    `json:"target_id"`
	TargetName  string    `json:"target_name"`
	TargetHost  string    `json:"target_host"`
	Status      string    `json:"status"` // "active", "closed", "terminated"
	StartedAt   time.Time `json:"started_at"`
	EndedAt     time.Time `json:"ended_at,omitempty"`
	BytesSent   int64     `json:"bytes_sent"`
	BytesRecv   int64     `json:"bytes_recv"`
	RecordingID string    `json:"recording_id,omitempty"`
}

// Role represents a user role for RBAC
type Role struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// Permission represents a permission in RBAC
type Permission struct {
	Resource string   `json:"resource"` // "ssh", "db", "users", "roles", etc.
	Actions  []string `json:"actions"`  // "read", "write", "delete", "admin"
	Targets  []string `json:"targets"`  // specific target IDs or "*" for all
}

// AuditEvent represents an audit log entry
type AuditEvent struct {
	ID         string                 `json:"id"`
	Timestamp  time.Time              `json:"timestamp"`
	EventType  string                 `json:"event_type"`
	UserID     string                 `json:"user_id"`
	Username   string                 `json:"username"`
	IPAddress  string                 `json:"ip_address"`
	Resource   string                 `json:"resource"`
	Action     string                 `json:"action"`
	TargetID   string                 `json:"target_id,omitempty"`
	TargetName string                 `json:"target_name,omitempty"`
	Status     string                 `json:"status"` // "success", "failure"
	Details    map[string]interface{} `json:"details,omitempty"`
}

// GlobalCredential represents a reusable SSH credential across servers
type GlobalCredential struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Username    string    `json:"username"`
	AuthType    string    `json:"auth_type"` // "password" or "key"
	Password    string    `json:"-"`
	PrivateKey  string    `json:"-"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SessionRecording represents a recorded SSH session
type SessionRecording struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	TargetID    string    `json:"target_id"`
	TargetName  string    `json:"target_name"`
	TargetHost  string    `json:"target_host"`
	StartedAt   time.Time `json:"started_at"`
	EndedAt     time.Time `json:"ended_at,omitempty"`
	Duration    int64     `json:"duration"` // Duration in seconds
	Size        int64     `json:"size"`     // Recording size in bytes
	EventCount  int       `json:"event_count"`
	Status      string    `json:"status"` // "recording", "completed", "failed"
	CreatedAt   time.Time `json:"created_at"`
}

// RecordingEvent represents a single event in a session recording
type RecordingEvent struct {
	ID          string  `json:"id"`
	RecordingID string  `json:"recording_id"`
	Timestamp   int64   `json:"timestamp"` // Milliseconds since recording start
	EventType   string  `json:"type"`      // "output", "input", "resize"
	Data        string  `json:"data"`
	Cols        int     `json:"cols,omitempty"`
	Rows        int     `json:"rows,omitempty"`
}

// UserGroup represents a group of users for access control
type UserGroup struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Members     []string  `json:"members"`      // User IDs
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ServerGroup represents a group of servers
type ServerGroup struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Servers     []string  `json:"servers"`      // Server IDs
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ServerAccess represents access permission to servers
type ServerAccess struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	
	// Who has access (at least one should be set)
	UserIDs       []string  `json:"user_ids,omitempty"`       // Direct user access
	UserGroupIDs  []string  `json:"user_group_ids,omitempty"` // User group access
	
	// What they can access (at least one should be set)
	ServerIDs     []string  `json:"server_ids,omitempty"`     // Direct server access
	ServerGroupIDs []string `json:"server_group_ids,omitempty"` // Server group access
	
	// Access permissions
	CanConnect    bool      `json:"can_connect"`    // Can establish SSH connection
	CanUpload     bool      `json:"can_upload"`     // Can upload files (SCP/SFTP)
	CanDownload   bool      `json:"can_download"`   // Can download files
	
	// Time-based access control
	ValidFrom     time.Time `json:"valid_from,omitempty"`
	ValidUntil    time.Time `json:"valid_until,omitempty"`
	
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CredentialGroup represents a group of credentials for access control
type CredentialGroup struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Credentials []string  `json:"credentials"`     // Credential IDs (both server-specific and global)
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CredentialAccess represents access permission to credentials
type CredentialAccess struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	
	// Who has access (at least one should be set)
	UserIDs       []string  `json:"user_ids,omitempty"`       // Direct user access
	UserGroupIDs  []string  `json:"user_group_ids,omitempty"` // User group access
	
	// What they can access (at least one should be set)
	CredentialIDs     []string  `json:"credential_ids,omitempty"`      // Direct credential access (server-specific)
	GlobalCredentialIDs []string `json:"global_credential_ids,omitempty"` // Global credential access
	CredentialGroupIDs []string `json:"credential_group_ids,omitempty"` // Credential group access
	
	// Access permissions
	CanUse        bool      `json:"can_use"`        // Can use credential to connect
	CanView       bool      `json:"can_view"`       // Can view credential details (not the actual key/password)
	CanManage     bool      `json:"can_manage"`     // Can edit/delete credential
	
	// Time-based access control
	ValidFrom     time.Time `json:"valid_from,omitempty"`
	ValidUntil    time.Time `json:"valid_until,omitempty"`
	
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
