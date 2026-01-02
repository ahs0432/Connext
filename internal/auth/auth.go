package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"connext/internal/models"
	"connext/internal/storage"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserDisabled       = errors.New("user account is disabled")
	ErrTokenExpired       = errors.New("token has expired")
	ErrInvalidToken       = errors.New("invalid token")
	ErrSessionNotFound    = errors.New("session not found")
)

// Claims represents JWT claims
type Claims struct {
	UserID   string   `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// AuthService handles authentication
type AuthService struct {
	jwtSecret     []byte
	tokenExpiry   time.Duration
	sessionExpiry time.Duration
	userRepo      *storage.UserRepository
	sessions      map[string]*models.Session
	mu            sync.RWMutex
}

// NewAuthService creates a new authentication service
func NewAuthService(jwtSecret string, tokenExpiryHours, sessionExpiryMinutes int, userRepo *storage.UserRepository) *AuthService {
	svc := &AuthService{
		jwtSecret:     []byte(jwtSecret),
		tokenExpiry:   time.Duration(tokenExpiryHours) * time.Hour,
		sessionExpiry: time.Duration(sessionExpiryMinutes) * time.Minute,
		userRepo:      userRepo,
		sessions:      make(map[string]*models.Session),
	}

	// Create default admin user if not exists
	if _, err := userRepo.GetByUsername("admin"); err != nil {
		svc.CreateUser("admin", "admin@localhost", "admin123", "Administrator", []string{"admin"})
	}

	return svc
}

// CreateUser creates a new user
func (s *AuthService) CreateUser(username, email, password, displayName string, roles []string) (*models.User, error) {
	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           generateID(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		Roles:        roles,
		IsActive:     true,
		MFAEnabled:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Authenticate authenticates a user with username and password
func (s *AuthService) Authenticate(username, password string) (*models.User, string, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, "", ErrUserNotFound
	}

	if !user.IsActive {
		return nil, "", ErrUserDisabled
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", err
	}

	// Update last login
	user.LastLoginAt = time.Now()
	s.userRepo.Update(user)

	return user, token, nil
}

// generateToken generates a JWT token for the user
func (s *AuthService) generateToken(user *models.User) (string, error) {
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Roles:    user.Roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// CreateSession creates a new session for a user
func (s *AuthService) CreateSession(userID, username, ipAddress, userAgent string) (*models.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionID := generateID()
	session := &models.Session{
		ID:           sessionID,
		UserID:       userID,
		Username:     username,
		Token:        generateID(),
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(s.sessionExpiry),
		LastActivity: time.Now(),
	}

	s.sessions[sessionID] = session
	return session, nil
}

// GetSession returns a session by ID
func (s *AuthService) GetSession(sessionID string) (*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return nil, ErrSessionNotFound
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, ErrTokenExpired
	}

	return session, nil
}

// RefreshSession updates the session expiry
func (s *AuthService) RefreshSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	session.ExpiresAt = time.Now().Add(s.sessionExpiry)
	session.LastActivity = time.Now()
	return nil
}

// DeleteSession removes a session
func (s *AuthService) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

// GetUser returns a user by username
func (s *AuthService) GetUser(username string) (*models.User, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetUserByID returns a user by ID
func (s *AuthService) GetUserByID(userID string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// ListUsers returns all users
func (s *AuthService) ListUsers() []*models.User {
	users, _ := s.userRepo.GetAll()
	return users
}

// DeleteUser removes a user
func (s *AuthService) DeleteUser(userID string) error {
	return s.userRepo.Delete(userID)
}

// UpdateUser updates a user (internal use)
func (s *AuthService) UpdateUserInternal(user *models.User) error {
	return s.userRepo.Update(user)
}

// UpdateUser updates a user's basic info
func (s *AuthService) UpdateUser(userID, email, displayName string, isActive *bool) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if email != "" {
		user.Email = email
	}
	if displayName != "" {
		user.DisplayName = displayName
	}
	if isActive != nil {
		user.IsActive = *isActive
	}
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUserRoles updates a user's roles
func (s *AuthService) UpdateUserRoles(userID string, roles []string) (*models.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user.Roles = roles
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword changes a user's password
func (s *AuthService) ChangePassword(userID string, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)
	user.UpdatedAt = time.Now()

	return s.userRepo.Update(user)
}

// generateID generates a random ID
func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
