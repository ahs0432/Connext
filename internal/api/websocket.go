package api

import (
	"io"
	"net/http"
	"time"

	"connext/internal/recording"
	"connext/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// WebSocketMessage represents a WebSocket message
type WebSocketMessage struct {
	Type string `json:"type"`
	Data string `json:"data,omitempty"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

// handleWebSocketTerminal handles WebSocket connections for terminal
func (s *Server) handleWebSocketTerminal(c *gin.Context) {
	sessionID := c.Param("sessionId")

	// Get SSH session
	conn, err := s.sshService.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	// Upgrade to WebSocket
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("WebSocket upgrade failed: %v", err)
		return
	}
	defer ws.Close()

	logger.Info("WebSocket connected for session: %s", sessionID)

	// Start recording
	var recorder *recording.Recorder
	if s.recordingService != nil {
		recorder, err = s.recordingService.StartRecording(
			sessionID,
			conn.Session.UserID,
			conn.Session.Username,
			conn.Session.TargetID,
			conn.Session.TargetName,
			conn.Session.TargetHost,
		)
		if err != nil {
			logger.Error("Failed to start recording: %v", err)
			// Continue without recording
		} else {
			conn.Session.RecordingID = recorder.GetRecordingID()
		}
	}

	// Create PTY session
	sshSession, err := s.sshService.CreatePTYSession(conn, 120, 40)
	if err != nil {
		logger.Error("Failed to create PTY session: %v", err)
		ws.WriteJSON(WebSocketMessage{Type: "error", Data: err.Error()})
		return
	}
	defer sshSession.Close()

	// Get stdin/stdout pipes
	stdin, err := sshSession.StdinPipe()
	if err != nil {
		logger.Error("Failed to get stdin pipe: %v", err)
		return
	}
	defer stdin.Close()

	stdout, err := sshSession.StdoutPipe()
	if err != nil {
		logger.Error("Failed to get stdout pipe: %v", err)
		return
	}

	// Start shell
	if err := sshSession.Shell(); err != nil {
		logger.Error("Failed to start shell: %v", err)
		ws.WriteJSON(WebSocketMessage{Type: "error", Data: err.Error()})
		return
	}

	// Channel to signal when to stop
	done := make(chan struct{})

	// Read from SSH stdout and send to WebSocket
	go func() {
		buf := make([]byte, 1024)
		for {
			select {
			case <-done:
				return
			default:
				n, err := stdout.Read(buf)
				if err != nil {
					if err != io.EOF {
						logger.Error("SSH stdout read error: %v", err)
					}
					close(done)
					return
				}
				if n > 0 {
					outputData := string(buf[:n])
					
					// Record output
					if recorder != nil {
						recorder.RecordOutput(outputData)
					}
					
					if err := ws.WriteJSON(WebSocketMessage{Type: "output", Data: outputData}); err != nil {
						logger.Error("WebSocket write error: %v", err)
						return
					}
				}
			}
		}
	}()

	// Cleanup function
	cleanup := func() {
		if recorder != nil {
			s.recordingService.StopRecording(sessionID)
		}
	}
	defer cleanup()

	// Read from WebSocket and send to SSH stdin
	for {
		select {
		case <-done:
			logger.Info("SSH session ended, closing WebSocket")
			return
		default:
			var msg WebSocketMessage
			ws.SetReadDeadline(time.Now().Add(60 * time.Second))
			if err := ws.ReadJSON(&msg); err != nil {
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					logger.Info("WebSocket closed normally")
				} else if websocket.IsUnexpectedCloseError(err) {
					logger.Error("WebSocket unexpected close: %v", err)
				}
				return
			}

			switch msg.Type {
			case "input":
				// Record input
				if recorder != nil {
					recorder.RecordInput(msg.Data)
				}
				
				if _, err := stdin.Write([]byte(msg.Data)); err != nil {
					logger.Error("SSH stdin write error: %v", err)
					return
				}
			case "resize":
				if msg.Cols > 0 && msg.Rows > 0 {
					// Record resize
					if recorder != nil {
						recorder.RecordResize(msg.Cols, msg.Rows)
					}
					
					sshSession.WindowChange(msg.Rows, msg.Cols)
				}
			case "ping":
				ws.WriteJSON(WebSocketMessage{Type: "pong"})
			}
		}
	}
}
