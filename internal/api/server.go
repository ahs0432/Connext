package api

import (
	"net/http"
	"strings"

	"connext/internal/audit"
	"connext/internal/auth"
	"connext/internal/rbac"
	"connext/internal/recording"
	"connext/internal/ssh"
	"connext/internal/storage"
	"connext/pkg/logger"

	"github.com/gin-gonic/gin"
)

// Server represents the API server
type Server struct {
	router           *gin.Engine
	authService      *auth.AuthService
	rbacService      *rbac.RBACService
	sshService       *ssh.SSHService
	auditService     *audit.AuditService
	globalCredRepo   *storage.GlobalCredentialRepository
	recordingService *recording.RecordingService
	groupHandlers    *GroupHandlers
}

// NewServer creates a new API server
func NewServer(
	authSvc *auth.AuthService,
	rbacSvc *rbac.RBACService,
	sshSvc *ssh.SSHService,
	auditSvc *audit.AuditService,
	globalCredRepo *storage.GlobalCredentialRepository,
	recordingSvc *recording.RecordingService,
	groupHandlers *GroupHandlers,
) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	s := &Server{
		router:           router,
		authService:      authSvc,
		rbacService:      rbacSvc,
		sshService:       sshSvc,
		auditService:     auditSvc,
		globalCredRepo:   globalCredRepo,
		recordingService: recordingSvc,
		groupHandlers:    groupHandlers,
	}

	s.setupRoutes()

	return s
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	// CORS middleware
	s.router.Use(s.corsMiddleware())

	// Serve static files
	s.router.Static("/static", "./web/static")
	s.router.LoadHTMLGlob("web/templates/*")

	// Web UI routes
	s.router.GET("/", s.handleIndex)
	s.router.GET("/login", s.handleLoginPage)
	s.router.GET("/dashboard", s.handleDashboard)
	s.router.GET("/terminal/:id", s.handleTerminalPage)

	// API routes
	api := s.router.Group("/api/v1")
	{
		// Auth routes (public)
		api.POST("/auth/login", s.handleLogin)
		api.POST("/auth/logout", s.authMiddleware(), s.handleLogout)
		api.GET("/auth/me", s.authMiddleware(), s.handleMe)

		// Protected routes
		protected := api.Group("")
		protected.Use(s.authMiddleware())
		{
			// Users
			protected.GET("/users", s.requirePermission("users", "read"), s.handleListUsers)
			protected.POST("/users", s.requirePermission("users", "write"), s.handleCreateUser)
			protected.GET("/users/:id", s.requirePermission("users", "read"), s.handleGetUser)
			protected.PUT("/users/:id", s.requirePermission("users", "write"), s.handleUpdateUser)
			protected.DELETE("/users/:id", s.requirePermission("users", "admin"), s.handleDeleteUser)
			protected.PUT("/users/:id/roles", s.requirePermission("users", "admin"), s.handleUpdateUserRoles)
			protected.PUT("/users/:id/password", s.requirePermission("users", "admin"), s.handleChangePassword)

			// Roles
			protected.GET("/roles", s.handleListRoles)
			protected.POST("/roles", s.requirePermission("roles", "write"), s.handleCreateRole)
			protected.GET("/roles/:id", s.handleGetRole)
			protected.PUT("/roles/:id", s.requirePermission("roles", "write"), s.handleUpdateRole)
			protected.DELETE("/roles/:id", s.requirePermission("roles", "admin"), s.handleDeleteRole)

			// SSH Targets
			protected.GET("/servers", s.handleListServers)
			protected.POST("/servers", s.requirePermission("ssh", "write"), s.handleCreateServer)
			protected.GET("/servers/:id", s.handleGetServer)
			protected.PUT("/servers/:id", s.requirePermission("ssh", "write"), s.handleUpdateServer)
			protected.DELETE("/servers/:id", s.requirePermission("ssh", "admin"), s.handleDeleteServer)
			protected.POST("/servers/:id/test", s.handleTestServer)

			// SSH Credentials (server-specific)
			protected.GET("/servers/:id/credentials", s.handleListCredentials)
			protected.POST("/servers/:id/credentials", s.requirePermission("ssh", "write"), s.handleCreateCredential)
			protected.GET("/servers/:id/credentials/:credId", s.handleGetCredential)
			protected.DELETE("/servers/:id/credentials/:credId", s.requirePermission("ssh", "write"), s.handleDeleteCredential)

			// Global Credentials (reusable across servers)
			protected.GET("/credentials", s.handleListGlobalCredentials)
			protected.POST("/credentials", s.requirePermission("ssh", "write"), s.handleCreateGlobalCredential)
			protected.GET("/credentials/:id", s.handleGetGlobalCredential)
			protected.PUT("/credentials/:id", s.requirePermission("ssh", "write"), s.handleUpdateGlobalCredential)
			protected.DELETE("/credentials/:id", s.requirePermission("ssh", "write"), s.handleDeleteGlobalCredential)

			// SSH Sessions
			protected.GET("/sessions", s.handleListSessions)
			protected.POST("/sessions", s.handleCreateSession)
			protected.DELETE("/sessions/:id", s.handleTerminateSession)

			// Session Recordings
			protected.GET("/recordings", s.handleListRecordings)
			protected.GET("/recordings/:id", s.handleGetRecording)
			protected.GET("/recordings/:id/events", s.handleGetRecordingEvents)
			protected.DELETE("/recordings/:id", s.requirePermission("audit", "admin"), s.handleDeleteRecording)

			// Audit logs
			protected.GET("/audit/events", s.requirePermission("audit", "read"), s.handleListAuditEvents)

			// User Groups
			protected.GET("/user-groups", s.groupHandlers.HandleListUserGroups)
			protected.POST("/user-groups", s.requirePermission("users", "write"), s.groupHandlers.HandleCreateUserGroup)
			protected.GET("/user-groups/:id", s.groupHandlers.HandleGetUserGroup)
			protected.PUT("/user-groups/:id", s.requirePermission("users", "write"), s.groupHandlers.HandleUpdateUserGroup)
			protected.DELETE("/user-groups/:id", s.requirePermission("users", "admin"), s.groupHandlers.HandleDeleteUserGroup)

			// Server Groups
			protected.GET("/server-groups", s.groupHandlers.HandleListServerGroups)
			protected.POST("/server-groups", s.requirePermission("ssh", "write"), s.groupHandlers.HandleCreateServerGroup)
			protected.GET("/server-groups/:id", s.groupHandlers.HandleGetServerGroup)
			protected.PUT("/server-groups/:id", s.requirePermission("ssh", "write"), s.groupHandlers.HandleUpdateServerGroup)
			protected.DELETE("/server-groups/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleDeleteServerGroup)

			// Server Access Rules
			protected.GET("/server-access", s.groupHandlers.HandleListServerAccess)
			protected.POST("/server-access", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleCreateServerAccess)
			protected.GET("/server-access/:id", s.groupHandlers.HandleGetServerAccess)
			protected.PUT("/server-access/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleUpdateServerAccess)
			protected.DELETE("/server-access/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleDeleteServerAccess)
			protected.GET("/server-access/check", s.groupHandlers.HandleCheckAccess)

			// Credential Groups
			protected.GET("/credential-groups", s.groupHandlers.HandleListCredentialGroups)
			protected.POST("/credential-groups", s.requirePermission("ssh", "write"), s.groupHandlers.HandleCreateCredentialGroup)
			protected.PUT("/credential-groups/:id", s.requirePermission("ssh", "write"), s.groupHandlers.HandleUpdateCredentialGroup)
			protected.DELETE("/credential-groups/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleDeleteCredentialGroup)

			// Credential Access Rules
			protected.GET("/credential-access", s.groupHandlers.HandleListCredentialAccess)
			protected.POST("/credential-access", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleCreateCredentialAccess)
			protected.PUT("/credential-access/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleUpdateCredentialAccess)
			protected.DELETE("/credential-access/:id", s.requirePermission("ssh", "admin"), s.groupHandlers.HandleDeleteCredentialAccess)
		}
	}

	// WebSocket for terminal
	s.router.GET("/ws/terminal/:sessionId", s.authMiddleware(), s.handleWebSocketTerminal)

	// Recording playback page
	s.router.GET("/playback/:id", s.handlePlaybackPage)
}

// corsMiddleware handles CORS
func (s *Server) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// authMiddleware validates JWT tokens
func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for token in header
		authHeader := c.GetHeader("Authorization")
		var token string

		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}

		// Check for token in query (for WebSocket)
		if token == "" {
			token = c.Query("token")
		}

		// Check for token in cookie
		if token == "" {
			cookie, err := c.Cookie("token")
			if err == nil {
				token = cookie
			}
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization token"})
			c.Abort()
			return
		}

		claims, err := s.authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("roles", claims.Roles)

		c.Next()
	}
}

// requirePermission checks if the user has the required permission
func (s *Server) requirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "no roles found"})
			c.Abort()
			return
		}

		userRoles := roles.([]string)
		if !s.rbacService.CheckPermission(userRoles, resource, action, "*") {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Handler returns the HTTP handler
func (s *Server) Handler() http.Handler {
	return s.router
}

// Run starts the server
func (s *Server) Run(addr string) error {
	logger.Info("Starting API server on %s", addr)
	return s.router.Run(addr)
}
