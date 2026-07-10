package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAppEnvironment = "development"
	defaultServerPort     = "8080"
	defaultReadTimeout    = 5 * time.Second
	defualtWriteTimeout   = 10 * time.Second
	defaultIdleTimeout    = 60 * time.Second
	defaultShutdown       = 10 * time.Second

	defaultDatabaseMaxOpenConnections = 25
	defaultDatabaseMaxIdleConnections = 10
	defaultDatabaseMaxIdleTime        = 15 * time.Minute
	defaultDatabaseMaxLifetime        = 1 * time.Hour
	defaultDatabaseConnectionTimeout  = 5 * time.Second
	defaultDatabaseHealthTimeout      = 2 * time.Second
)

type Config struct {
	AppEnvironment string
	Server         ServerConfig
	Database       DatabaseConfig
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	URL                string
	MaxOpenConnections int
	MaxIdleConnections int
	MaxIdleTime        time.Duration
	MaxLifeTime        time.Duration
	ConnectionTimeout  time.Duration
	HealthCheckTimeout time.Duration
}

func Load() (Config, error) {
	readTimeout, err := readDuration(
		"SERVER_READ_TIMEOUT",
		defaultReadTimeout,
	)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := readDuration(
		"SERVER_WRITE_TIMEOUT",
		defualtWriteTimeout,
	)
	if err != nil {
		return Config{}, err
	}
	idleTimeout, err := readDuration(
		"SERVER_IDLE_TIMEOUT",
		defaultIdleTimeout,
	)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := readDuration(
		"SERVER_SHUTDOWN_TIMEOUT",
		defaultShutdown,
	)
	if err != nil {
		return Config{}, err
	}

	databaseURL, err := readRequiredString("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}

	maxOpenConnections, err := readInt(
		"DATABASE_MAX_OPEN_CONNECTIONS",
		defaultDatabaseMaxOpenConnections,
	)
	if err != nil {
		return Config{}, err
	}

	maxIdleConnections, err := readInt(
		"DATABASE_MAX_IDLE_CONNECTIONS",
		defaultDatabaseMaxIdleConnections,
	)
	if err != nil {
		return Config{}, err
	}

	maxIdleTime, err := readDuration(
		"DATABASE_MAX_IDLE_TIME",
		defaultDatabaseMaxIdleTime,
	)
	if err != nil {
		return Config{}, err
	}

	maxLifetime, err := readDuration(
		"DATABASE_MAX_LIFETIME",
		defaultDatabaseMaxLifetime,
	)
	if err != nil {
		return Config{}, err
	}

	connectionTimeout, err := readDuration(
		"DATABASE_CONNECTION_TIMEOUT",
		defaultDatabaseConnectionTimeout,
	)
	if err != nil {
		return Config{}, err
	}

	healthCheckTimeout, err := readDuration(
		"DATABASE_HEALTH_CHECK_TIMEOUT",
		defaultDatabaseHealthTimeout,
	)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppEnvironment: strings.ToLower(
			strings.TrimSpace(
				readString("APP_ENV", defaultAppEnvironment),
			),
		),
		Server: ServerConfig{
			Port: strings.TrimSpace(
				readString("SERVER_PORT", defaultServerPort),
			),
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			IdleTimeout:     idleTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		Database: DatabaseConfig{
			URL:                databaseURL,
			MaxOpenConnections: maxOpenConnections,
			MaxIdleConnections: maxIdleConnections,
			MaxIdleTime:        maxIdleTime,
			MaxLifeTime:        maxLifetime,
			ConnectionTimeout:  connectionTimeout,
			HealthCheckTimeout: healthCheckTimeout,
		},
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func readString(name string, defaultValue string) string {
	value, exists := os.LookupEnv(name)
	if !exists {
		return defaultValue
	}
	return value
}

func readRequiredString(name string) (string, error) {
	value, exists := os.LookupEnv(name)

	if !exists {
		return "", fmt.Errorf(
			"%s is required",
			name,
		)
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return "", fmt.Errorf(
			"%s cannot be empty",
			name,
		)
	}

	return value, nil
}

func readInt(
	name string,
	defaultValue int,
) (int, error) {
	value, exists := os.LookupEnv(name)
	if !exists {
		return defaultValue, nil
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return 0, fmt.Errorf(
			"%s cannot be empty",
			name,
		)
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf(
			"%s must be a valid integer: %q",
			name,
			value,
		)
	}

	return number, nil
}

func readDuration(name string, defaultValue time.Duration) (time.Duration, error) {
	value, exists := os.LookupEnv(name)
	if !exists {
		return defaultValue, nil
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("%s cannot be empty", name)
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf(
			"invalid value for %s: %q: %w",
			name,
			value,
			err,
		)
	}

	return duration, nil
}

func (cfg Config) validate() error {
	switch cfg.AppEnvironment {
	case "development", "testing", "production":
	default:
		return fmt.Errorf(
			"unsupported APP_ENV %q: expected development, testing, or production",
			cfg.AppEnvironment,
		)
	}

	if cfg.Server.Port == "" {
		return fmt.Errorf("SERVER_PORT cannot be empty")
	}

	port, err := strconv.Atoi(cfg.Server.Port)
	if err != nil {
		return fmt.Errorf(
			"SERVER_PORT must be a number: %q",
			cfg.Server.Port,
		)
	}

	if port < 1 || port > 65535 {
		return fmt.Errorf(
			"SERVER_PORT must be between 1 and 65535",
		)
	}

	if cfg.Server.ReadTimeout <= 0 {
		return fmt.Errorf("SERVER_READ_TIMEOUT must be greater than zero")
	}

	if cfg.Server.WriteTimeout <= 0 {
		return fmt.Errorf("SERVER_WRITE_TIMEOUT must be greater than zero")
	}

	if cfg.Server.IdleTimeout <= 0 {
		return fmt.Errorf("SERVER_IDLE_TIMEOUT must be greater than zero")
	}

	if cfg.Server.ShutdownTimeout <= 0 {
		return fmt.Errorf("SERVER_SHUTDOWN_TIMEOUT must be greater than zero")
	}

	return nil
}
