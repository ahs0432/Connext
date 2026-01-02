package recording

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"connext/internal/models"
	"connext/internal/storage"
	"connext/pkg/logger"
)

// Recorder handles session recording
type Recorder struct {
	repo         *storage.RecordingRepository
	recording    *models.SessionRecording
	startTime    time.Time
	eventBuffer  []*models.RecordingEvent
	bufferMu     sync.Mutex
	flushTicker  *time.Ticker
	done         chan struct{}
	totalSize    int64
	eventCounter int
}

// RecordingService manages session recordings
type RecordingService struct {
	repo      *storage.RecordingRepository
	recorders map[string]*Recorder
	mu        sync.RWMutex
}

// NewRecordingService creates a new recording service
func NewRecordingService(repo *storage.RecordingRepository) *RecordingService {
	return &RecordingService{
		repo:      repo,
		recorders: make(map[string]*Recorder),
	}
}

// StartRecording starts recording a session
func (s *RecordingService) StartRecording(sessionID, userID, username, targetID, targetName, targetHost string) (*Recorder, error) {
	recordingID := generateID()
	now := time.Now()

	recording := &models.SessionRecording{
		ID:         recordingID,
		SessionID:  sessionID,
		UserID:     userID,
		Username:   username,
		TargetID:   targetID,
		TargetName: targetName,
		TargetHost: targetHost,
		StartedAt:  now,
		Status:     "recording",
		CreatedAt:  now,
	}

	if err := s.repo.Create(recording); err != nil {
		return nil, err
	}

	recorder := &Recorder{
		repo:        s.repo,
		recording:   recording,
		startTime:   now,
		eventBuffer: make([]*models.RecordingEvent, 0, 100),
		done:        make(chan struct{}),
	}

	// Start periodic flush
	recorder.flushTicker = time.NewTicker(5 * time.Second)
	go recorder.flushLoop()

	s.mu.Lock()
	s.recorders[sessionID] = recorder
	s.mu.Unlock()

	logger.Info("Session recording started: session=%s recording=%s", sessionID, recordingID)

	return recorder, nil
}

// GetRecorder returns the recorder for a session
func (s *RecordingService) GetRecorder(sessionID string) *Recorder {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.recorders[sessionID]
}

// StopRecording stops recording a session
func (s *RecordingService) StopRecording(sessionID string) error {
	s.mu.Lock()
	recorder, exists := s.recorders[sessionID]
	if exists {
		delete(s.recorders, sessionID)
	}
	s.mu.Unlock()

	if !exists {
		return nil
	}

	return recorder.Stop()
}

// GetRecording retrieves a recording by ID
func (s *RecordingService) GetRecording(recordingID string) (*models.SessionRecording, error) {
	return s.repo.GetByID(recordingID)
}

// GetRecordingBySession retrieves a recording by session ID
func (s *RecordingService) GetRecordingBySession(sessionID string) (*models.SessionRecording, error) {
	return s.repo.GetBySessionID(sessionID)
}

// ListRecordings returns all recordings
func (s *RecordingService) ListRecordings() ([]*models.SessionRecording, error) {
	return s.repo.GetAll()
}

// ListRecordingsByUser returns recordings for a specific user
func (s *RecordingService) ListRecordingsByUser(userID string) ([]*models.SessionRecording, error) {
	return s.repo.GetByUserID(userID)
}

// GetRecordingEvents retrieves all events for a recording
func (s *RecordingService) GetRecordingEvents(recordingID string) ([]*models.RecordingEvent, error) {
	return s.repo.GetEvents(recordingID)
}

// DeleteRecording deletes a recording
func (s *RecordingService) DeleteRecording(recordingID string) error {
	return s.repo.Delete(recordingID)
}

// RecordOutput records terminal output
func (r *Recorder) RecordOutput(data string) {
	r.recordEvent("output", data, 0, 0)
}

// RecordInput records terminal input
func (r *Recorder) RecordInput(data string) {
	r.recordEvent("input", data, 0, 0)
}

// RecordResize records terminal resize
func (r *Recorder) RecordResize(cols, rows int) {
	r.recordEvent("resize", "", cols, rows)
}

// recordEvent records a generic event
func (r *Recorder) recordEvent(eventType, data string, cols, rows int) {
	event := &models.RecordingEvent{
		ID:          generateID(),
		RecordingID: r.recording.ID,
		Timestamp:   time.Since(r.startTime).Milliseconds(),
		EventType:   eventType,
		Data:        data,
		Cols:        cols,
		Rows:        rows,
	}

	r.bufferMu.Lock()
	r.eventBuffer = append(r.eventBuffer, event)
	r.totalSize += int64(len(data))
	r.eventCounter++
	r.bufferMu.Unlock()
}

// flushLoop periodically flushes the event buffer to the database
func (r *Recorder) flushLoop() {
	for {
		select {
		case <-r.done:
			return
		case <-r.flushTicker.C:
			r.flush()
		}
	}
}

// flush writes buffered events to the database
func (r *Recorder) flush() {
	r.bufferMu.Lock()
	if len(r.eventBuffer) == 0 {
		r.bufferMu.Unlock()
		return
	}

	events := r.eventBuffer
	r.eventBuffer = make([]*models.RecordingEvent, 0, 100)
	r.bufferMu.Unlock()

	if err := r.repo.AddEventsBatch(events); err != nil {
		logger.Error("Failed to flush recording events: %v", err)
		// Re-add events to buffer on failure
		r.bufferMu.Lock()
		r.eventBuffer = append(events, r.eventBuffer...)
		r.bufferMu.Unlock()
	}
}

// Stop stops the recorder and finalizes the recording
func (r *Recorder) Stop() error {
	// Stop the flush ticker
	r.flushTicker.Stop()
	close(r.done)

	// Final flush
	r.flush()

	// Update recording metadata
	now := time.Now()
	r.recording.EndedAt = now
	r.recording.Duration = int64(now.Sub(r.startTime).Seconds())
	r.recording.Status = "completed"

	// Get final counts from database
	if count, err := r.repo.GetEventCount(r.recording.ID); err == nil {
		r.recording.EventCount = count
	}
	if size, err := r.repo.GetRecordingSize(r.recording.ID); err == nil {
		r.recording.Size = size
	}

	if err := r.repo.Update(r.recording); err != nil {
		logger.Error("Failed to finalize recording: %v", err)
		return err
	}

	logger.Info("Session recording completed: recording=%s duration=%ds events=%d size=%d",
		r.recording.ID, r.recording.Duration, r.recording.EventCount, r.recording.Size)

	return nil
}

// GetRecordingID returns the recording ID
func (r *Recorder) GetRecordingID() string {
	return r.recording.ID
}

// generateID generates a random ID
func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
