package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"connext/internal/models"
	"connext/internal/storage"
	"connext/pkg/logger"

	"golang.org/x/crypto/ssh"
)

var (
	ErrTargetNotFound     = errors.New("target not found")
	ErrConnectionFailed   = errors.New("connection failed")
	ErrSessionNotFound    = errors.New("session not found")
	ErrCredentialNotFound = errors.New("credential not found")
)

// SSHService handles SSH proxy functionality
type SSHService struct {
	targetRepo  *storage.SSHTargetRepository
	credRepo    *storage.SSHCredentialRepository
	sessions    map[string]*SSHConnection
	hostKey     ssh.Signer
	mu          sync.RWMutex
}

// SSHConnection represents an active SSH connection
type SSHConnection struct {
	Session    *models.SSHSession
	Client     *ssh.Client
	StdinPipe  io.WriteCloser
	StdoutPipe io.Reader
	Started    time.Time
}

// NewSSHService creates a new SSH service
func NewSSHService(hostKeyPath string, targetRepo *storage.SSHTargetRepository, credRepo *storage.SSHCredentialRepository) (*SSHService, error) {
	svc := &SSHService{
		targetRepo: targetRepo,
		credRepo:   credRepo,
		sessions:   make(map[string]*SSHConnection),
	}

	// Load or generate host key
	hostKey, err := svc.loadOrGenerateHostKey(hostKeyPath)
	if err != nil {
		logger.Warn("Could not load host key: %v, continuing without", err)
	} else {
		svc.hostKey = hostKey
	}

	// Add demo targets if none exist
	svc.addDemoTargets()

	return svc, nil
}

// loadOrGenerateHostKey loads or generates an SSH host key
func (s *SSHService) loadOrGenerateHostKey(keyPath string) (ssh.Signer, error) {
	// Try to load existing key
	keyData, err := os.ReadFile(keyPath)
	if err == nil {
		return ssh.ParsePrivateKey(keyData)
	}

	// Generate new key
	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return nil, err
	}

	// Encode to PEM
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	// Save to file
	dir := filepath.Dir(keyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	if err := os.WriteFile(keyPath, privateKeyPEM, 0600); err != nil {
		return nil, err
	}

	return ssh.ParsePrivateKey(privateKeyPEM)
}

// addDemoTargets adds demo SSH targets if none exist
func (s *SSHService) addDemoTargets() {
	// Check if any targets exist
	targets, _ := s.targetRepo.GetAll()
	if len(targets) > 0 {
		return
	}

	// Demo target - localhost
	s.AddTarget("demo-localhost", "localhost", 22, "Local SSH Server", map[string]string{
		"environment": "demo",
		"type":        "linux",
	})
}

// AddTarget adds a new SSH target
func (s *SSHService) AddTarget(name, hostname string, port int, description string, labels map[string]string) *models.SSHTarget {
	target := &models.SSHTarget{
		ID:          generateID(),
		Name:        name,
		Hostname:    hostname,
		Port:        port,
		Description: description,
		Labels:      labels,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.targetRepo.Create(target); err != nil {
		logger.Error("Failed to add target: %v", err)
		return nil
	}
	return target
}

// GetTarget returns a target by ID
func (s *SSHService) GetTarget(id string) (*models.SSHTarget, error) {
	target, err := s.targetRepo.GetByID(id)
	if err != nil {
		return nil, ErrTargetNotFound
	}
	return target, nil
}

// ListTargets returns all SSH targets
func (s *SSHService) ListTargets() []*models.SSHTarget {
	targets, err := s.targetRepo.GetAll()
	if err != nil {
		logger.Error("Failed to list targets: %v", err)
		return []*models.SSHTarget{}
	}
	return targets
}

// UpdateTarget updates an SSH target
func (s *SSHService) UpdateTarget(id string, name, hostname string, port int, description string) (*models.SSHTarget, error) {
	target, err := s.targetRepo.GetByID(id)
	if err != nil {
		return nil, ErrTargetNotFound
	}

	target.Name = name
	target.Hostname = hostname
	target.Port = port
	target.Description = description
	target.UpdatedAt = time.Now()

	if err := s.targetRepo.Update(target); err != nil {
		return nil, err
	}

	return target, nil
}

// DeleteTarget deletes an SSH target
func (s *SSHService) DeleteTarget(id string) error {
	return s.targetRepo.Delete(id)
}

// AddCredential adds SSH credentials for a target
func (s *SSHService) AddCredential(targetID, username, password, privateKey string) (*models.SSHCredential, error) {
	authType := "password"
	if privateKey != "" {
		authType = "key"
	}

	cred := &models.SSHCredential{
		ID:         generateID(),
		TargetID:   targetID,
		Username:   username,
		AuthType:   authType,
		Password:   password,
		PrivateKey: privateKey,
		CreatedAt:  time.Now(),
	}

	if err := s.credRepo.Create(cred); err != nil {
		return nil, err
	}

	return cred, nil
}

// GetCredential returns a credential by ID
func (s *SSHService) GetCredential(id string) (*models.SSHCredential, error) {
	return s.credRepo.GetByID(id)
}

// GetCredentialByTargetAndUser returns a credential by target and username
func (s *SSHService) GetCredentialByTargetAndUser(targetID, username string) (*models.SSHCredential, error) {
	return s.credRepo.GetByTargetAndUsername(targetID, username)
}

// ListCredentials returns all credentials for a target
func (s *SSHService) ListCredentials(targetID string) ([]*models.SSHCredential, error) {
	return s.credRepo.GetByTarget(targetID)
}

// UpdateCredential updates a credential
func (s *SSHService) UpdateCredential(id, username, authType, password, privateKey string) (*models.SSHCredential, error) {
	cred, err := s.credRepo.GetByID(id)
	if err != nil {
		return nil, ErrCredentialNotFound
	}

	cred.Username = username
	cred.AuthType = authType
	cred.Password = password
	cred.PrivateKey = privateKey

	if err := s.credRepo.Update(cred); err != nil {
		return nil, err
	}

	return cred, nil
}

// DeleteCredential deletes a credential
func (s *SSHService) DeleteCredential(id string) error {
	return s.credRepo.Delete(id)
}

// ConnectOptions holds options for SSH connection
type ConnectOptions struct {
	UserID      string
	Username    string
	TargetID    string
	SSHUser     string
	SSHPassword string
	PrivateKey  string
	Passphrase  string
}

// Connect establishes an SSH connection to a target (password auth)
func (s *SSHService) Connect(userID, username, targetID, sshUser, sshPassword string) (*SSHConnection, error) {
	return s.ConnectWithOptions(ConnectOptions{
		UserID:      userID,
		Username:    username,
		TargetID:    targetID,
		SSHUser:     sshUser,
		SSHPassword: sshPassword,
	})
}

// ConnectWithKey establishes an SSH connection using private key
func (s *SSHService) ConnectWithKey(userID, username, targetID, sshUser, privateKey, passphrase string) (*SSHConnection, error) {
	return s.ConnectWithOptions(ConnectOptions{
		UserID:     userID,
		Username:   username,
		TargetID:   targetID,
		SSHUser:    sshUser,
		PrivateKey: privateKey,
		Passphrase: passphrase,
	})
}

// ConnectWithOptions establishes an SSH connection with flexible options
func (s *SSHService) ConnectWithOptions(opts ConnectOptions) (*SSHConnection, error) {
	target, err := s.targetRepo.GetByID(opts.TargetID)
	if err != nil {
		return nil, ErrTargetNotFound
	}

	// Build auth methods
	authMethods, err := s.buildAuthMethods(opts)
	if err != nil {
		return nil, err
	}

	// Configure SSH client
	config := &ssh.ClientConfig{
		User:            opts.SSHUser,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: Implement proper host key verification
		Timeout:         10 * time.Second,
	}

	// Connect to the target
	addr := fmt.Sprintf("%s:%d", target.Hostname, target.Port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConnectionFailed, err)
	}

	// Create session record
	sessionID := generateID()
	session := &models.SSHSession{
		ID:         sessionID,
		UserID:     opts.UserID,
		Username:   opts.Username,
		TargetID:   opts.TargetID,
		TargetName: target.Name,
		TargetHost: target.Hostname,
		Status:     "active",
		StartedAt:  time.Now(),
	}

	conn := &SSHConnection{
		Session: session,
		Client:  client,
		Started: time.Now(),
	}

	s.mu.Lock()
	s.sessions[sessionID] = conn
	s.mu.Unlock()

	logger.Info("SSH session started: user=%s target=%s", opts.Username, target.Name)

	return conn, nil
}

// CreatePTYSession creates a PTY session on an SSH connection
func (s *SSHService) CreatePTYSession(conn *SSHConnection, cols, rows int) (*ssh.Session, error) {
	session, err := conn.Client.NewSession()
	if err != nil {
		return nil, err
	}

	// Request PTY
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		session.Close()
		return nil, err
	}

	return session, nil
}

// GetSession returns an SSH session by ID
func (s *SSHService) GetSession(sessionID string) (*SSHConnection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conn, exists := s.sessions[sessionID]
	if !exists {
		return nil, ErrSessionNotFound
	}
	return conn, nil
}

// ListSessions returns all active SSH sessions
func (s *SSHService) ListSessions() []*models.SSHSession {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]*models.SSHSession, 0, len(s.sessions))
	for _, conn := range s.sessions {
		sessions = append(sessions, conn.Session)
	}
	return sessions
}

// CloseSession closes an SSH session
func (s *SSHService) CloseSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, exists := s.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	conn.Session.Status = "closed"
	conn.Session.EndedAt = time.Now()

	if conn.Client != nil {
		conn.Client.Close()
	}

	delete(s.sessions, sessionID)

	logger.Info("SSH session closed: session=%s user=%s", sessionID, conn.Session.Username)

	return nil
}

// TerminateSession forcefully terminates an SSH session
func (s *SSHService) TerminateSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, exists := s.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	conn.Session.Status = "terminated"
	conn.Session.EndedAt = time.Now()

	if conn.Client != nil {
		conn.Client.Close()
	}

	delete(s.sessions, sessionID)

	logger.Info("SSH session terminated: session=%s user=%s", sessionID, conn.Session.Username)

	return nil
}

// TestConnection tests connectivity to a target
func (s *SSHService) TestConnection(targetID string) error {
	target, err := s.targetRepo.GetByID(targetID)
	if err != nil {
		return ErrTargetNotFound
	}

	addr := fmt.Sprintf("%s:%d", target.Hostname, target.Port)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}

// buildAuthMethods builds SSH authentication methods based on options
func (s *SSHService) buildAuthMethods(opts ConnectOptions) ([]ssh.AuthMethod, error) {
	var authMethods []ssh.AuthMethod

	// Private key authentication
	if opts.PrivateKey != "" {
		signer, err := s.parsePrivateKey(opts.PrivateKey, opts.Passphrase)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	// Password authentication
	if opts.SSHPassword != "" {
		authMethods = append(authMethods, ssh.Password(opts.SSHPassword))
	}

	if len(authMethods) == 0 {
		return nil, errors.New("no authentication method provided")
	}

	return authMethods, nil
}

// parsePrivateKey parses a private key with optional passphrase
func (s *SSHService) parsePrivateKey(privateKey, passphrase string) (ssh.Signer, error) {
	keyBytes := []byte(privateKey)

	// Try parsing without passphrase first
	if passphrase == "" {
		signer, err := ssh.ParsePrivateKey(keyBytes)
		if err == nil {
			return signer, nil
		}
		// If it fails, it might need a passphrase
		return nil, fmt.Errorf("failed to parse private key (may require passphrase): %w", err)
	}

	// Parse with passphrase
	signer, err := ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(passphrase))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key with passphrase: %w", err)
	}

	return signer, nil
}

// ValidatePrivateKey validates a private key format
func (s *SSHService) ValidatePrivateKey(privateKey, passphrase string) error {
	_, err := s.parsePrivateKey(privateKey, passphrase)
	return err
}

// generateID generates a random ID
func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}
