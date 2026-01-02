package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"connext/internal/models"
	"connext/internal/ssh"

	"github.com/gin-gonic/gin"
)

// CreateServerRequest represents a create server request
type CreateServerRequest struct {
	Name        string            `json:"name" binding:"required"`
	Hostname    string            `json:"hostname" binding:"required"`
	Port        int               `json:"port"`
	Description string            `json:"description"`
	Labels      map[string]string `json:"labels"`
}

// handleListServers returns all SSH servers (filtered by access)
func (s *Server) handleListServers(c *gin.Context) {
	targets := s.sshService.ListTargets()
	
	// Check if user is admin
	userRoles, _ := c.Get("roles")
	isAdmin := false
	if roles, ok := userRoles.([]string); ok {
		for _, r := range roles {
			if r == "admin" {
				isAdmin = true
				break
			}
		}
	}
	
	// Admin sees all servers
	if isAdmin || s.groupHandlers == nil {
		c.JSON(http.StatusOK, targets)
		return
	}
	
	// Filter servers by access permission
	userID, _ := c.Get("userID")
	var accessibleServers []*models.SSHTarget
	
	for _, target := range targets {
		hasAccess, _ := s.groupHandlers.CheckUserServerAccess(userID.(string), target.ID)
		if hasAccess {
			accessibleServers = append(accessibleServers, target)
		}
	}
	
	if accessibleServers == nil {
		accessibleServers = []*models.SSHTarget{}
	}
	
	c.JSON(http.StatusOK, accessibleServers)
}

// handleCreateServer creates a new SSH server
func (s *Server) handleCreateServer(c *gin.Context) {
	var req CreateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Port == 0 {
		req.Port = 22
	}

	target := s.sshService.AddTarget(req.Name, req.Hostname, req.Port, req.Description, req.Labels)
	c.JSON(http.StatusCreated, target)
}

// handleGetServer returns a specific SSH server
func (s *Server) handleGetServer(c *gin.Context) {
	id := c.Param("id")

	target, err := s.sshService.GetTarget(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return
	}

	// Check access permission
	if !s.checkServerAccess(c, id) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버에 접근할 권한이 없습니다"})
		return
	}

	c.JSON(http.StatusOK, target)
}

// checkServerAccess checks if current user has access to a server
func (s *Server) checkServerAccess(c *gin.Context, serverID string) bool {
	userRoles, _ := c.Get("roles")
	if roles, ok := userRoles.([]string); ok {
		for _, r := range roles {
			if r == "admin" {
				return true
			}
		}
	}
	
	if s.groupHandlers == nil {
		return true // No access control configured
	}
	
	userID, _ := c.Get("userID")
	hasAccess, _ := s.groupHandlers.CheckUserServerAccess(userID.(string), serverID)
	return hasAccess
}

// handleUpdateServer updates an SSH server
func (s *Server) handleUpdateServer(c *gin.Context) {
	id := c.Param("id")
	
	// Check access permission
	if !s.checkServerAccess(c, id) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버를 수정할 권한이 없습니다"})
		return
	}

	var req CreateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Port == 0 {
		req.Port = 22
	}

	target, err := s.sshService.UpdateTarget(id, req.Name, req.Hostname, req.Port, req.Description)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return
	}

	c.JSON(http.StatusOK, target)
}

// handleDeleteServer deletes an SSH server
func (s *Server) handleDeleteServer(c *gin.Context) {
	id := c.Param("id")
	
	// Check access permission
	if !s.checkServerAccess(c, id) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버를 삭제할 권한이 없습니다"})
		return
	}

	if err := s.sshService.DeleteTarget(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "server deleted"})
}

// handleTestServer tests connectivity to an SSH server
func (s *Server) handleTestServer(c *gin.Context) {
	id := c.Param("id")

	if err := s.sshService.TestConnection(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "connection successful", "success": true})
}

// CreateSessionRequest represents a create session request
type CreateSessionRequest struct {
	TargetID           string `json:"target_id" binding:"required"`
	CredentialID       string `json:"credential_id"`        // Optional: use server-specific saved credential
	GlobalCredentialID string `json:"global_credential_id"` // Optional: use global credential
	SSHUsername        string `json:"ssh_username"`
	SSHPassword        string `json:"ssh_password"`
	PrivateKey         string `json:"private_key"`
	Passphrase         string `json:"passphrase"`
	AuthType           string `json:"auth_type"` // "password" or "key"
}

// handleListSessions returns all SSH sessions
func (s *Server) handleListSessions(c *gin.Context) {
	sessions := s.sshService.ListSessions()
	c.JSON(http.StatusOK, sessions)
}

// handleCreateSession creates a new SSH session
func (s *Server) handleCreateSession(c *gin.Context) {
	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	userID, _ := c.Get("userID")
	username, _ := c.Get("username")
	userRoles, _ := c.Get("roles")

	// Check if user is admin (skip access control)
	isAdmin := false
	if roles, ok := userRoles.([]string); ok {
		for _, r := range roles {
			if r == "admin" {
				isAdmin = true
				break
			}
		}
	}

	// Check server access permission (unless admin)
	if !isAdmin && s.groupHandlers != nil {
		hasAccess, permissions := s.groupHandlers.CheckUserServerAccess(userID.(string), req.TargetID)
		if !hasAccess || !permissions["can_connect"] {
			c.JSON(http.StatusForbidden, gin.H{"error": "이 서버에 접근할 권한이 없습니다"})
			return
		}
	}

	// If global_credential_id is provided, load the global credential
	if req.GlobalCredentialID != "" {
		// Check credential access permission (unless admin)
		if !isAdmin && s.groupHandlers != nil {
			hasAccess, permissions := s.groupHandlers.CheckUserCredentialAccess(userID.(string), req.GlobalCredentialID, true)
			if !hasAccess || !permissions["can_use"] {
				c.JSON(http.StatusForbidden, gin.H{"error": "이 자격 증명에 접근할 권한이 없습니다"})
				return
			}
		}
		
		cred, err := s.globalCredRepo.GetByID(req.GlobalCredentialID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "global credential not found"})
			return
		}
		req.SSHUsername = cred.Username
		req.AuthType = cred.AuthType
		req.SSHPassword = cred.Password
		req.PrivateKey = cred.PrivateKey
	} else if req.CredentialID != "" {
		// Check credential access permission (unless admin)
		if !isAdmin && s.groupHandlers != nil {
			hasAccess, permissions := s.groupHandlers.CheckUserCredentialAccess(userID.(string), req.CredentialID, false)
			if !hasAccess || !permissions["can_use"] {
				c.JSON(http.StatusForbidden, gin.H{"error": "이 자격 증명에 접근할 권한이 없습니다"})
				return
			}
		}
		
		// If credential_id is provided, load the saved credential
		cred, err := s.sshService.GetCredential(req.CredentialID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "saved credential not found"})
			return
		}
		req.SSHUsername = cred.Username
		req.AuthType = cred.AuthType
		req.SSHPassword = cred.Password
		req.PrivateKey = cred.PrivateKey
	}

	// Validate required fields
	if req.SSHUsername == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ssh_username is required"})
		return
	}

	// Validate authentication method
	if req.AuthType == "" {
		if req.PrivateKey != "" {
			req.AuthType = "key"
		} else {
			req.AuthType = "password"
		}
	}

	if req.AuthType == "password" && req.SSHPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password is required for password authentication"})
		return
	}

	if req.AuthType == "key" && req.PrivateKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "private key is required for key authentication"})
		return
	}

	var conn *ssh.SSHConnection
	var err error

	if req.AuthType == "key" {
		conn, err = s.sshService.ConnectWithKey(
			userID.(string),
			username.(string),
			req.TargetID,
			req.SSHUsername,
			req.PrivateKey,
			req.Passphrase,
		)
	} else {
		conn, err = s.sshService.Connect(
			userID.(string),
			username.(string),
			req.TargetID,
			req.SSHUsername,
			req.SSHPassword,
		)
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log SSH connection
	target, _ := s.sshService.GetTarget(req.TargetID)
	s.auditService.LogSSHConnect(userID.(string), username.(string), c.ClientIP(), req.TargetID, target.Name)

	c.JSON(http.StatusCreated, conn.Session)
}

// handleTerminateSession terminates an SSH session
func (s *Server) handleTerminateSession(c *gin.Context) {
	id := c.Param("id")

	if err := s.sshService.TerminateSession(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "session terminated"})
}

// handleListAuditEvents returns audit events
func (s *Server) handleListAuditEvents(c *gin.Context) {
	eventType := c.Query("event_type")
	userID := c.Query("user_id")
	resource := c.Query("resource")

	events := s.auditService.GetEvents(eventType, userID, resource, 100)
	c.JSON(http.StatusOK, events)
}

// CredentialRequest represents a credential request
type CredentialRequest struct {
	TargetID   string `json:"target_id" binding:"required"`
	Username   string `json:"username" binding:"required"`
	AuthType   string `json:"auth_type"` // "password" or "key"
	Password   string `json:"password"`
	PrivateKey string `json:"private_key"`
}

// handleListCredentials returns credentials for a server
func (s *Server) handleListCredentials(c *gin.Context) {
	targetID := c.Param("id")
	
	// Check access permission
	if !s.checkServerAccess(c, targetID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버에 접근할 권한이 없습니다"})
		return
	}
	
	creds, err := s.sshService.ListCredentials(targetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	userID, _ := c.Get("userID")
	userRoles, _ := c.Get("roles")
	
	// Check if user is admin (skip access control)
	isAdmin := false
	if roles, ok := userRoles.([]string); ok {
		for _, r := range roles {
			if r == "admin" {
				isAdmin = true
				break
			}
		}
	}
	
	// Filter credentials by access permission (unless admin)
	var accessibleCreds []*models.SSHCredential
	if isAdmin || s.groupHandlers == nil {
		accessibleCreds = creds
	} else {
		accessibleCreds = []*models.SSHCredential{}
		for _, cred := range creds {
			hasAccess, permissions := s.groupHandlers.CheckUserCredentialAccess(userID.(string), cred.ID, false)
			if hasAccess && (permissions["can_use"] || permissions["can_view"]) {
				accessibleCreds = append(accessibleCreds, cred)
			}
		}
	}
	
	// Mask sensitive data for security
	for _, cred := range accessibleCreds {
		if cred.Password != "" {
			cred.Password = "********"
		}
		if cred.PrivateKey != "" {
			cred.PrivateKey = "[SSH KEY SAVED]"
		}
	}
	
	c.JSON(http.StatusOK, accessibleCreds)
}

// handleCreateCredential creates a new credential
func (s *Server) handleCreateCredential(c *gin.Context) {
	var req CredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	// Check access permission
	if !s.checkServerAccess(c, req.TargetID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버에 자격 증명을 추가할 권한이 없습니다"})
		return
	}
	
	if req.AuthType == "" {
		if req.PrivateKey != "" {
			req.AuthType = "key"
		} else {
			req.AuthType = "password"
		}
	}
	
	cred, err := s.sshService.AddCredential(req.TargetID, req.Username, req.Password, req.PrivateKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Mask sensitive data
	if cred.Password != "" {
		cred.Password = "********"
	}
	if cred.PrivateKey != "" {
		cred.PrivateKey = "[SSH KEY SAVED]"
	}
	
	c.JSON(http.StatusCreated, cred)
}

// handleGetCredential returns a specific credential
func (s *Server) handleGetCredential(c *gin.Context) {
	id := c.Param("credId")
	
	cred, err := s.sshService.GetCredential(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}
	
	// Return actual data for connection use
	c.JSON(http.StatusOK, cred)
}

// handleDeleteCredential deletes a credential
func (s *Server) handleDeleteCredential(c *gin.Context) {
	id := c.Param("credId")
	targetID := c.Param("id")
	
	// Check access permission
	if !s.checkServerAccess(c, targetID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "이 서버의 자격 증명을 삭제할 권한이 없습니다"})
		return
	}
	
	if err := s.sshService.DeleteCredential(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "credential deleted"})
}

// GlobalCredentialRequest represents a global credential request
type GlobalCredentialRequest struct {
	Name        string `json:"name" binding:"required"`
	Username    string `json:"username" binding:"required"`
	AuthType    string `json:"auth_type"` // "password" or "key"
	Password    string `json:"password"`
	PrivateKey  string `json:"private_key"`
	Description string `json:"description"`
}

// handleListGlobalCredentials returns all global credentials
func (s *Server) handleListGlobalCredentials(c *gin.Context) {
	creds, err := s.globalCredRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	userID, _ := c.Get("userID")
	userRoles, _ := c.Get("roles")
	
	// Check if user is admin (skip access control)
	isAdmin := false
	if roles, ok := userRoles.([]string); ok {
		for _, r := range roles {
			if r == "admin" {
				isAdmin = true
				break
			}
		}
	}
	
	// Filter credentials by access permission (unless admin)
	var accessibleCreds []*models.GlobalCredential
	if isAdmin || s.groupHandlers == nil {
		accessibleCreds = creds
	} else {
		accessibleCreds = []*models.GlobalCredential{}
		for _, cred := range creds {
			hasAccess, permissions := s.groupHandlers.CheckUserCredentialAccess(userID.(string), cred.ID, true)
			if hasAccess && (permissions["can_use"] || permissions["can_view"]) {
				accessibleCreds = append(accessibleCreds, cred)
			}
		}
	}
	
	// Mask sensitive data
	for _, cred := range accessibleCreds {
		if cred.Password != "" {
			cred.Password = "********"
		}
		if cred.PrivateKey != "" {
			cred.PrivateKey = "[SSH KEY SAVED]"
		}
	}
	
	c.JSON(http.StatusOK, accessibleCreds)
}

// handleCreateGlobalCredential creates a new global credential
func (s *Server) handleCreateGlobalCredential(c *gin.Context) {
	var req GlobalCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	if req.AuthType == "" {
		if req.PrivateKey != "" {
			req.AuthType = "key"
		} else {
			req.AuthType = "password"
		}
	}
	
	cred := &models.GlobalCredential{
		ID:          generateCredID(),
		Name:        req.Name,
		Username:    req.Username,
		AuthType:    req.AuthType,
		Password:    req.Password,
		PrivateKey:  req.PrivateKey,
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	if err := s.globalCredRepo.Create(cred); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Mask sensitive data
	if cred.Password != "" {
		cred.Password = "********"
	}
	if cred.PrivateKey != "" {
		cred.PrivateKey = "[SSH KEY SAVED]"
	}
	
	c.JSON(http.StatusCreated, cred)
}

// handleGetGlobalCredential returns a specific global credential
func (s *Server) handleGetGlobalCredential(c *gin.Context) {
	id := c.Param("id")
	
	cred, err := s.globalCredRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}
	
	// Return actual data for connection use
	c.JSON(http.StatusOK, cred)
}

// handleUpdateGlobalCredential updates a global credential
func (s *Server) handleUpdateGlobalCredential(c *gin.Context) {
	id := c.Param("id")
	
	var req GlobalCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	
	cred, err := s.globalCredRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}
	
	cred.Name = req.Name
	cred.Username = req.Username
	cred.Description = req.Description
	
	// Only update auth fields if provided
	if req.AuthType != "" {
		cred.AuthType = req.AuthType
	}
	if req.Password != "" {
		cred.Password = req.Password
	}
	if req.PrivateKey != "" {
		cred.PrivateKey = req.PrivateKey
	}
	
	if err := s.globalCredRepo.Update(cred); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// Mask sensitive data
	if cred.Password != "" {
		cred.Password = "********"
	}
	if cred.PrivateKey != "" {
		cred.PrivateKey = "[SSH KEY SAVED]"
	}
	
	c.JSON(http.StatusOK, cred)
}

// handleDeleteGlobalCredential deletes a global credential
func (s *Server) handleDeleteGlobalCredential(c *gin.Context) {
	id := c.Param("id")
	
	if err := s.globalCredRepo.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "credential deleted"})
}

// ===== Recording Handlers =====

// handleListRecordings returns all session recordings
func (s *Server) handleListRecordings(c *gin.Context) {
	recordings, err := s.recordingService.ListRecordings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list recordings"})
		return
	}
	
	if recordings == nil {
		recordings = []*models.SessionRecording{}
	}
	
	c.JSON(http.StatusOK, recordings)
}

// handleGetRecording returns a specific recording
func (s *Server) handleGetRecording(c *gin.Context) {
	id := c.Param("id")
	
	recording, err := s.recordingService.GetRecording(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "recording not found"})
		return
	}
	
	c.JSON(http.StatusOK, recording)
}

// handleGetRecordingEvents returns all events for a recording
func (s *Server) handleGetRecordingEvents(c *gin.Context) {
	id := c.Param("id")
	
	events, err := s.recordingService.GetRecordingEvents(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get recording events"})
		return
	}
	
	if events == nil {
		events = []*models.RecordingEvent{}
	}
	
	c.JSON(http.StatusOK, events)
}

// handleDeleteRecording deletes a recording
func (s *Server) handleDeleteRecording(c *gin.Context) {
	id := c.Param("id")
	
	if err := s.recordingService.DeleteRecording(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "recording not found"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "recording deleted"})
}

// generateCredID generates a unique credential ID
func generateCredID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
