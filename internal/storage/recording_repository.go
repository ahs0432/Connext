package storage

import (
	"database/sql"
	"time"

	"connext/internal/models"
)

// RecordingRepository handles session recording storage
type RecordingRepository struct {
	db *sql.DB
}

// NewRecordingRepository creates a new recording repository
func NewRecordingRepository(database *Database) *RecordingRepository {
	return &RecordingRepository{db: database.GetDB()}
}

// Create creates a new session recording
func (r *RecordingRepository) Create(recording *models.SessionRecording) error {
	query := `INSERT INTO session_recordings (id, session_id, user_id, username, target_id, target_name, target_host, started_at, status, created_at)
              VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		recording.ID,
		recording.SessionID,
		recording.UserID,
		recording.Username,
		recording.TargetID,
		recording.TargetName,
		recording.TargetHost,
		recording.StartedAt,
		recording.Status,
		recording.CreatedAt,
	)
	return err
}

// Update updates a session recording
func (r *RecordingRepository) Update(recording *models.SessionRecording) error {
	query := `UPDATE session_recordings SET ended_at = ?, duration = ?, size = ?, event_count = ?, status = ? WHERE id = ?`

	_, err := r.db.Exec(query,
		recording.EndedAt,
		recording.Duration,
		recording.Size,
		recording.EventCount,
		recording.Status,
		recording.ID,
	)
	return err
}

// GetByID retrieves a recording by ID
func (r *RecordingRepository) GetByID(id string) (*models.SessionRecording, error) {
	query := `SELECT id, session_id, user_id, username, target_id, target_name, target_host, started_at, ended_at, duration, size, event_count, status, created_at
              FROM session_recordings WHERE id = ?`

	row := r.db.QueryRow(query, id)
	recording := &models.SessionRecording{}
	var endedAt sql.NullTime

	err := row.Scan(
		&recording.ID,
		&recording.SessionID,
		&recording.UserID,
		&recording.Username,
		&recording.TargetID,
		&recording.TargetName,
		&recording.TargetHost,
		&recording.StartedAt,
		&endedAt,
		&recording.Duration,
		&recording.Size,
		&recording.EventCount,
		&recording.Status,
		&recording.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if endedAt.Valid {
		recording.EndedAt = endedAt.Time
	}

	return recording, nil
}

// GetBySessionID retrieves a recording by session ID
func (r *RecordingRepository) GetBySessionID(sessionID string) (*models.SessionRecording, error) {
	query := `SELECT id, session_id, user_id, username, target_id, target_name, target_host, started_at, ended_at, duration, size, event_count, status, created_at
              FROM session_recordings WHERE session_id = ?`

	row := r.db.QueryRow(query, sessionID)
	recording := &models.SessionRecording{}
	var endedAt sql.NullTime

	err := row.Scan(
		&recording.ID,
		&recording.SessionID,
		&recording.UserID,
		&recording.Username,
		&recording.TargetID,
		&recording.TargetName,
		&recording.TargetHost,
		&recording.StartedAt,
		&endedAt,
		&recording.Duration,
		&recording.Size,
		&recording.EventCount,
		&recording.Status,
		&recording.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if endedAt.Valid {
		recording.EndedAt = endedAt.Time
	}

	return recording, nil
}

// GetAll retrieves all session recordings
func (r *RecordingRepository) GetAll() ([]*models.SessionRecording, error) {
	query := `SELECT id, session_id, user_id, username, target_id, target_name, target_host, started_at, ended_at, duration, size, event_count, status, created_at
              FROM session_recordings ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recordings []*models.SessionRecording
	for rows.Next() {
		recording := &models.SessionRecording{}
		var endedAt sql.NullTime

		err := rows.Scan(
			&recording.ID,
			&recording.SessionID,
			&recording.UserID,
			&recording.Username,
			&recording.TargetID,
			&recording.TargetName,
			&recording.TargetHost,
			&recording.StartedAt,
			&endedAt,
			&recording.Duration,
			&recording.Size,
			&recording.EventCount,
			&recording.Status,
			&recording.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if endedAt.Valid {
			recording.EndedAt = endedAt.Time
		}

		recordings = append(recordings, recording)
	}

	return recordings, nil
}

// GetByUserID retrieves all recordings for a user
func (r *RecordingRepository) GetByUserID(userID string) ([]*models.SessionRecording, error) {
	query := `SELECT id, session_id, user_id, username, target_id, target_name, target_host, started_at, ended_at, duration, size, event_count, status, created_at
              FROM session_recordings WHERE user_id = ? ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recordings []*models.SessionRecording
	for rows.Next() {
		recording := &models.SessionRecording{}
		var endedAt sql.NullTime

		err := rows.Scan(
			&recording.ID,
			&recording.SessionID,
			&recording.UserID,
			&recording.Username,
			&recording.TargetID,
			&recording.TargetName,
			&recording.TargetHost,
			&recording.StartedAt,
			&endedAt,
			&recording.Duration,
			&recording.Size,
			&recording.EventCount,
			&recording.Status,
			&recording.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if endedAt.Valid {
			recording.EndedAt = endedAt.Time
		}

		recordings = append(recordings, recording)
	}

	return recordings, nil
}

// Delete deletes a session recording
func (r *RecordingRepository) Delete(id string) error {
	query := `DELETE FROM session_recordings WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

// AddEvent adds a recording event
func (r *RecordingRepository) AddEvent(event *models.RecordingEvent) error {
	query := `INSERT INTO recording_events (id, recording_id, timestamp, event_type, data, cols, rows)
              VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		event.ID,
		event.RecordingID,
		event.Timestamp,
		event.EventType,
		event.Data,
		event.Cols,
		event.Rows,
	)
	return err
}

// AddEventsBatch adds multiple recording events in a batch
func (r *RecordingRepository) AddEventsBatch(events []*models.RecordingEvent) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO recording_events (id, recording_id, timestamp, event_type, data, cols, rows)
                              VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, event := range events {
		_, err := stmt.Exec(
			event.ID,
			event.RecordingID,
			event.Timestamp,
			event.EventType,
			event.Data,
			event.Cols,
			event.Rows,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// GetEvents retrieves all events for a recording
func (r *RecordingRepository) GetEvents(recordingID string) ([]*models.RecordingEvent, error) {
	query := `SELECT id, recording_id, timestamp, event_type, data, cols, rows
              FROM recording_events WHERE recording_id = ? ORDER BY timestamp ASC`

	rows, err := r.db.Query(query, recordingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.RecordingEvent
	for rows.Next() {
		event := &models.RecordingEvent{}
		var cols, rowsVal sql.NullInt64

		err := rows.Scan(
			&event.ID,
			&event.RecordingID,
			&event.Timestamp,
			&event.EventType,
			&event.Data,
			&cols,
			&rowsVal,
		)
		if err != nil {
			return nil, err
		}

		if cols.Valid {
			event.Cols = int(cols.Int64)
		}
		if rowsVal.Valid {
			event.Rows = int(rowsVal.Int64)
		}

		events = append(events, event)
	}

	return events, nil
}

// GetEventCount returns the number of events for a recording
func (r *RecordingRepository) GetEventCount(recordingID string) (int, error) {
	query := `SELECT COUNT(*) FROM recording_events WHERE recording_id = ?`
	var count int
	err := r.db.QueryRow(query, recordingID).Scan(&count)
	return count, err
}

// GetRecordingSize returns the total size of events for a recording
func (r *RecordingRepository) GetRecordingSize(recordingID string) (int64, error) {
	query := `SELECT COALESCE(SUM(LENGTH(data)), 0) FROM recording_events WHERE recording_id = ?`
	var size int64
	err := r.db.QueryRow(query, recordingID).Scan(&size)
	return size, err
}

// CleanupOldRecordings deletes recordings older than the specified duration
func (r *RecordingRepository) CleanupOldRecordings(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	query := `DELETE FROM session_recordings WHERE created_at < ?`
	_, err := r.db.Exec(query, cutoff)
	return err
}
