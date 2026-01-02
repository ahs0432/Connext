package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"connext/internal/models"
	"connext/internal/storage"
	"connext/pkg/logger"
)

// EventType constants
const (
	EventTypeLogin           = "auth.login"
	EventTypeLogout          = "auth.logout"
	EventTypeLoginFailed     = "auth.login_failed"
	EventTypeSSHConnect      = "ssh.connect"
	EventTypeSSHDisconnect   = "ssh.disconnect"
	EventTypeSSHCommand      = "ssh.command"
	EventTypeUserCreate      = "user.create"
	EventTypeUserUpdate      = "user.update"
	EventTypeUserDelete      = "user.delete"
	EventTypeRoleChange      = "rbac.role_change"
	EventTypePermissionCheck = "rbac.permission_check"
	EventTypeTargetCreate    = "target.create"
	EventTypeTargetUpdate    = "target.update"
	EventTypeTargetDelete    = "target.delete"
)

// AuditService handles audit logging
type AuditService struct {
	enabled   bool
	logPath   string
	auditRepo *storage.AuditRepository
	file      *os.File
	mu        sync.RWMutex
}

// NewAuditService creates a new audit service
func NewAuditService(enabled bool, logPath string, auditRepo *storage.AuditRepository) (*AuditService, error) {
	svc := &AuditService{
		enabled:   enabled,
		logPath:   logPath,
		auditRepo: auditRepo,
	}

	if enabled && logPath != "" {
		// Create directory if it doesn't exist
		dir := filepath.Dir(logPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}

		file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		svc.file = file
	}

	return svc, nil
}

// Log records an audit event
func (s *AuditService) Log(eventType, userID, username, ipAddress, resource, action, targetID, targetName, status string, details map[string]interface{}) {
	if !s.enabled {
		return
	}

	event := &models.AuditEvent{
		ID:         generateEventID(),
		Timestamp:  time.Now(),
		EventType:  eventType,
		UserID:     userID,
		Username:   username,
		IPAddress:  ipAddress,
		Resource:   resource,
		Action:     action,
		TargetID:   targetID,
		TargetName: targetName,
		Status:     status,
		Details:    details,
	}

	// Save to database
	if s.auditRepo != nil {
		if err := s.auditRepo.Create(event); err != nil {
			logger.Error("Failed to save audit event to database: %v", err)
		}
	}

	// Write to file
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file != nil {
		if data, err := json.Marshal(event); err == nil {
			s.file.Write(append(data, '\n'))
		}
	}

	// Also log to standard logger
	logger.Info("AUDIT: [%s] user=%s resource=%s action=%s target=%s status=%s",
		eventType, username, resource, action, targetName, status)
}

// LogLogin logs a login event
func (s *AuditService) LogLogin(userID, username, ipAddress string, success bool) {
	status := "success"
	eventType := EventTypeLogin
	if !success {
		status = "failure"
		eventType = EventTypeLoginFailed
	}
	s.Log(eventType, userID, username, ipAddress, "auth", "login", "", "", status, nil)
}

// LogLogout logs a logout event
func (s *AuditService) LogLogout(userID, username, ipAddress string) {
	s.Log(EventTypeLogout, userID, username, ipAddress, "auth", "logout", "", "", "success", nil)
}

// LogSSHConnect logs an SSH connection event
func (s *AuditService) LogSSHConnect(userID, username, ipAddress, targetID, targetName string) {
	s.Log(EventTypeSSHConnect, userID, username, ipAddress, "ssh", "connect", targetID, targetName, "success", nil)
}

// LogSSHDisconnect logs an SSH disconnection event
func (s *AuditService) LogSSHDisconnect(userID, username, ipAddress, targetID, targetName string, duration time.Duration) {
	s.Log(EventTypeSSHDisconnect, userID, username, ipAddress, "ssh", "disconnect", targetID, targetName, "success", map[string]interface{}{
		"duration_seconds": duration.Seconds(),
	})
}

// GetEvents returns audit events with optional filtering
func (s *AuditService) GetEvents(eventType, userID, resource string, limit int) []*models.AuditEvent {
	if s.auditRepo == nil {
		return []*models.AuditEvent{}
	}

	events, err := s.auditRepo.GetRecent(eventType, userID, resource, limit)
	if err != nil {
		logger.Error("Failed to get audit events: %v", err)
		return []*models.AuditEvent{}
	}

	return events
}

// GetEventsByTimeRange returns events within a time range
func (s *AuditService) GetEventsByTimeRange(start, end time.Time, limit int) []*models.AuditEvent {
	if s.auditRepo == nil {
		return []*models.AuditEvent{}
	}

	events, err := s.auditRepo.GetByTimeRange(start, end, limit)
	if err != nil {
		logger.Error("Failed to get audit events: %v", err)
		return []*models.AuditEvent{}
	}

	return events
}

// Close closes the audit file
func (s *AuditService) Close() error {
	if s.file != nil {
		return s.file.Close()
	}
	return nil
}

// generateEventID generates a unique event ID
func generateEventID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}
