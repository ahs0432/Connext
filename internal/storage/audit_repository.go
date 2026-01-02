package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"connext/internal/models"
)

// AuditRepository handles audit event database operations
type AuditRepository struct {
	db *Database
}

// NewAuditRepository creates a new audit repository
func NewAuditRepository(db *Database) *AuditRepository {
	return &AuditRepository{db: db}
}

// Create creates a new audit event
func (r *AuditRepository) Create(event *models.AuditEvent) error {
	detailsJSON, _ := json.Marshal(event.Details)

	_, err := r.db.db.Exec(`
		INSERT INTO audit_events (id, timestamp, event_type, user_id, username, ip_address, resource, action, target_id, target_name, status, details)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, event.ID, event.Timestamp, event.EventType, event.UserID, event.Username,
		event.IPAddress, event.Resource, event.Action, event.TargetID, event.TargetName,
		event.Status, string(detailsJSON))

	return err
}

// GetByID gets an audit event by ID
func (r *AuditRepository) GetByID(id string) (*models.AuditEvent, error) {
	row := r.db.db.QueryRow(`
		SELECT id, timestamp, event_type, user_id, username, ip_address, resource, action, target_id, target_name, status, details
		FROM audit_events WHERE id = ?
	`, id)

	return r.scanEvent(row)
}

// GetRecent gets recent audit events with optional filters
func (r *AuditRepository) GetRecent(eventType, userID, resource string, limit int) ([]*models.AuditEvent, error) {
	query := `
		SELECT id, timestamp, event_type, user_id, username, ip_address, resource, action, target_id, target_name, status, details
		FROM audit_events WHERE 1=1
	`
	args := []interface{}{}

	if eventType != "" {
		query += " AND event_type = ?"
		args = append(args, eventType)
	}
	if userID != "" {
		query += " AND user_id = ?"
		args = append(args, userID)
	}
	if resource != "" {
		query += " AND resource = ?"
		args = append(args, resource)
	}

	query += " ORDER BY timestamp DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := r.db.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.AuditEvent
	for rows.Next() {
		event, err := r.scanEventRows(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

// GetByTimeRange gets audit events within a time range
func (r *AuditRepository) GetByTimeRange(start, end time.Time, limit int) ([]*models.AuditEvent, error) {
	query := `
		SELECT id, timestamp, event_type, user_id, username, ip_address, resource, action, target_id, target_name, status, details
		FROM audit_events WHERE timestamp BETWEEN ? AND ?
		ORDER BY timestamp DESC
	`
	args := []interface{}{start, end}

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := r.db.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.AuditEvent
	for rows.Next() {
		event, err := r.scanEventRows(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

// DeleteOlderThan deletes audit events older than a given time
func (r *AuditRepository) DeleteOlderThan(before time.Time) (int64, error) {
	result, err := r.db.db.Exec(`DELETE FROM audit_events WHERE timestamp < ?`, before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Count returns the total number of audit events
func (r *AuditRepository) Count() (int64, error) {
	var count int64
	err := r.db.db.QueryRow(`SELECT COUNT(*) FROM audit_events`).Scan(&count)
	return count, err
}

// scanEvent scans an event from a row
func (r *AuditRepository) scanEvent(row *sql.Row) (*models.AuditEvent, error) {
	var event models.AuditEvent
	var userID, username, ipAddress, resource, action, targetID, targetName, detailsJSON sql.NullString

	err := row.Scan(
		&event.ID, &event.Timestamp, &event.EventType, &userID, &username,
		&ipAddress, &resource, &action, &targetID, &targetName,
		&event.Status, &detailsJSON,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	event.UserID = getString(userID)
	event.Username = getString(username)
	event.IPAddress = getString(ipAddress)
	event.Resource = getString(resource)
	event.Action = getString(action)
	event.TargetID = getString(targetID)
	event.TargetName = getString(targetName)

	if detailsJSON.Valid && detailsJSON.String != "" {
		json.Unmarshal([]byte(detailsJSON.String), &event.Details)
	}

	return &event, nil
}

// scanEventRows scans an event from rows
func (r *AuditRepository) scanEventRows(rows *sql.Rows) (*models.AuditEvent, error) {
	var event models.AuditEvent
	var userID, username, ipAddress, resource, action, targetID, targetName, detailsJSON sql.NullString

	err := rows.Scan(
		&event.ID, &event.Timestamp, &event.EventType, &userID, &username,
		&ipAddress, &resource, &action, &targetID, &targetName,
		&event.Status, &detailsJSON,
	)
	if err != nil {
		return nil, err
	}

	event.UserID = getString(userID)
	event.Username = getString(username)
	event.IPAddress = getString(ipAddress)
	event.Resource = getString(resource)
	event.Action = getString(action)
	event.TargetID = getString(targetID)
	event.TargetName = getString(targetName)

	if detailsJSON.Valid && detailsJSON.String != "" {
		json.Unmarshal([]byte(detailsJSON.String), &event.Details)
	}

	return &event, nil
}

// SSHSessionRepository handles SSH session history database operations
type SSHSessionRepository struct {
	db *Database
}

// NewSSHSessionRepository creates a new SSH session repository
func NewSSHSessionRepository(db *Database) *SSHSessionRepository {
	return &SSHSessionRepository{db: db}
}

// Create creates a new SSH session record
func (r *SSHSessionRepository) Create(session *models.SSHSession) error {
	_, err := r.db.db.Exec(`
		INSERT INTO ssh_sessions (id, user_id, username, target_id, target_name, target_host, status, started_at, ended_at, bytes_sent, bytes_recv, recording_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, session.ID, session.UserID, session.Username, session.TargetID, session.TargetName,
		session.TargetHost, session.Status, session.StartedAt, nullTime(session.EndedAt),
		session.BytesSent, session.BytesRecv, session.RecordingID)

	return err
}

// Update updates an SSH session record
func (r *SSHSessionRepository) Update(session *models.SSHSession) error {
	_, err := r.db.db.Exec(`
		UPDATE ssh_sessions SET status = ?, ended_at = ?, bytes_sent = ?, bytes_recv = ?
		WHERE id = ?
	`, session.Status, nullTime(session.EndedAt), session.BytesSent, session.BytesRecv, session.ID)

	return err
}

// GetByID gets an SSH session by ID
func (r *SSHSessionRepository) GetByID(id string) (*models.SSHSession, error) {
	row := r.db.db.QueryRow(`
		SELECT id, user_id, username, target_id, target_name, target_host, status, started_at, ended_at, bytes_sent, bytes_recv, recording_id
		FROM ssh_sessions WHERE id = ?
	`, id)

	return r.scanSession(row)
}

// GetRecent gets recent SSH sessions
func (r *SSHSessionRepository) GetRecent(limit int) ([]*models.SSHSession, error) {
	rows, err := r.db.db.Query(`
		SELECT id, user_id, username, target_id, target_name, target_host, status, started_at, ended_at, bytes_sent, bytes_recv, recording_id
		FROM ssh_sessions ORDER BY started_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*models.SSHSession
	for rows.Next() {
		session, err := r.scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// GetByUserID gets SSH sessions for a user
func (r *SSHSessionRepository) GetByUserID(userID string, limit int) ([]*models.SSHSession, error) {
	rows, err := r.db.db.Query(`
		SELECT id, user_id, username, target_id, target_name, target_host, status, started_at, ended_at, bytes_sent, bytes_recv, recording_id
		FROM ssh_sessions WHERE user_id = ? ORDER BY started_at DESC LIMIT ?
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*models.SSHSession
	for rows.Next() {
		session, err := r.scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// scanSession scans a session from a row
func (r *SSHSessionRepository) scanSession(row *sql.Row) (*models.SSHSession, error) {
	var session models.SSHSession
	var endedAt sql.NullTime
	var recordingID sql.NullString

	err := row.Scan(
		&session.ID, &session.UserID, &session.Username, &session.TargetID,
		&session.TargetName, &session.TargetHost, &session.Status, &session.StartedAt,
		&endedAt, &session.BytesSent, &session.BytesRecv, &recordingID,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	session.EndedAt = getTime(endedAt)
	session.RecordingID = getString(recordingID)

	return &session, nil
}

// scanSessionRows scans a session from rows
func (r *SSHSessionRepository) scanSessionRows(rows *sql.Rows) (*models.SSHSession, error) {
	var session models.SSHSession
	var endedAt sql.NullTime
	var recordingID sql.NullString

	err := rows.Scan(
		&session.ID, &session.UserID, &session.Username, &session.TargetID,
		&session.TargetName, &session.TargetHost, &session.Status, &session.StartedAt,
		&endedAt, &session.BytesSent, &session.BytesRecv, &recordingID,
	)
	if err != nil {
		return nil, err
	}

	session.EndedAt = getTime(endedAt)
	session.RecordingID = getString(recordingID)

	return &session, nil
}
