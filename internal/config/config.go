package config

import (
	"os"
	"strconv"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig
	Auth     AuthConfig
	SSH      SSHConfig
	Database DatabaseConfig
	Audit    AuditConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host string
	Port int
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	JWTSecret     string
	TokenExpiry   int // in hours
	SessionExpiry int // in minutes
}

// SSHConfig holds SSH proxy configuration
type SSHConfig struct {
	HostKeyPath    string
	DefaultTimeout int // in seconds
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// AuditConfig holds audit logging configuration
type AuditConfig struct {
	Enabled  bool
	LogPath  string
	LogLevel string
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnvAsInt("SERVER_PORT", 8080),
		},
		Auth: AuthConfig{
			JWTSecret:     getEnv("JWT_SECRET", "your-super-secret-key-change-in-production"),
			TokenExpiry:   getEnvAsInt("TOKEN_EXPIRY_HOURS", 24),
			SessionExpiry: getEnvAsInt("SESSION_EXPIRY_MINUTES", 30),
		},
		SSH: SSHConfig{
			HostKeyPath:    getEnv("SSH_HOST_KEY_PATH", "./keys/host_key"),
			DefaultTimeout: getEnvAsInt("SSH_DEFAULT_TIMEOUT", 300),
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "sqlite"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "connext"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "connext.db"),
		},
		Audit: AuditConfig{
			Enabled:  getEnvAsBool("AUDIT_ENABLED", true),
			LogPath:  getEnv("AUDIT_LOG_PATH", "./logs/audit.log"),
			LogLevel: getEnv("AUDIT_LOG_LEVEL", "info"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
