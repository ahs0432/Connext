package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"connext/internal/api"
	"connext/internal/audit"
	"connext/internal/auth"
	"connext/internal/config"
	"connext/internal/rbac"
	"connext/internal/recording"
	"connext/internal/ssh"
	"connext/internal/storage"
	"connext/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logLevel := logger.ParseLevel(cfg.Audit.LogLevel)
	if cfg.Audit.LogPath != "" {
		fileLogger, err := logger.NewFileLogger(cfg.Audit.LogPath, logLevel)
		if err != nil {
			fmt.Printf("Warning: Could not create file logger: %v\n", err)
		} else {
			logger.SetDefault(fileLogger)
		}
	}

	logger.Info("Starting Connext...")
	logger.Info("Configuration loaded: server=%s:%d", cfg.Server.Host, cfg.Server.Port)

	// Initialize database
	db, err := storage.NewDatabase("./data/connext.db")
	if err != nil {
		logger.Error("Failed to initialize database: %v", err)
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("Database initialized")

	// Create repositories
	userRepo := storage.NewUserRepository(db)
	sshTargetRepo := storage.NewSSHTargetRepository(db)
	sshCredRepo := storage.NewSSHCredentialRepository(db)
	globalCredRepo := storage.NewGlobalCredentialRepository(db)
	auditRepo := storage.NewAuditRepository(db)
	recordingRepo := storage.NewRecordingRepository(db)
	userGroupRepo := storage.NewUserGroupRepository(db)
	serverGroupRepo := storage.NewServerGroupRepository(db)
	serverAccessRepo := storage.NewServerAccessRepository(db)
	credentialGroupRepo := storage.NewCredentialGroupRepository(db)
	credentialAccessRepo := storage.NewCredentialAccessRepository(db, credentialGroupRepo)
	logger.Info("Repositories initialized")

	// Initialize services
	authService := auth.NewAuthService(
		cfg.Auth.JWTSecret,
		cfg.Auth.TokenExpiry,
		cfg.Auth.SessionExpiry,
		userRepo,
	)
	logger.Info("Auth service initialized")

	rbacService := rbac.NewRBACService()
	logger.Info("RBAC service initialized")

	sshService, err := ssh.NewSSHService(cfg.SSH.HostKeyPath, sshTargetRepo, sshCredRepo)
	if err != nil {
		logger.Error("Failed to initialize SSH service: %v", err)
		os.Exit(1)
	}
	logger.Info("SSH service initialized")

	auditService, err := audit.NewAuditService(cfg.Audit.Enabled, cfg.Audit.LogPath, auditRepo)
	if err != nil {
		logger.Error("Failed to initialize audit service: %v", err)
		os.Exit(1)
	}
	defer auditService.Close()
	logger.Info("Audit service initialized")

	// Initialize recording service
	recordingService := recording.NewRecordingService(recordingRepo)
	logger.Info("Recording service initialized")

	// Initialize group handlers
	groupHandlers := api.NewGroupHandlers(userGroupRepo, serverGroupRepo, serverAccessRepo, credentialGroupRepo, credentialAccessRepo, userRepo, sshTargetRepo)
	logger.Info("Group handlers initialized")

	// Create API server
	server := api.NewServer(authService, rbacService, sshService, auditService, globalCredRepo, recordingService, groupHandlers)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Shutting down...")
		os.Exit(0)
	}()

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Info("Server listening on http://%s", addr)
	logger.Info("Default credentials: admin / admin123")

	if err := server.Run(addr); err != nil {
		logger.Error("Server error: %v", err)
		os.Exit(1)
	}
}
