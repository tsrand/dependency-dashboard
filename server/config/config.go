// Package config contains configuration structures.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	// ShutdownDelay how long to wait before the service shutdown. Gives some time for child routines to complete.
	ShutdownDelay = 2 * time.Second

	// ReadHeaderTimeout timeout for HTTP header reading.
	ReadHeaderTimeout = 5 * time.Second

	// DefaultContextTimeout when context should expire.
	DefaultContextTimeout = 5 * time.Second

	// DefaultGRPCTimeout
	DefaultGRPCTimeout = 10 * time.Second

	// DefaultRESTTimeout
	DefaultRESTTimeout = 15 * time.Second

	// DefaultLogLevel is info.
	DefaultLogLevel = "info"

	// GRPCPoolCapacity default pool capacity.
	GRPCPoolCapacity = 5
)

// Config main service configuration.
type Config struct {
	LogLevel string   `yaml:"log_level"`
	DB       DBConfig `yaml:"db"`
	REST     Port     `yaml:"rest"`
	DepsDev  DepsDev  `yaml:"depsdev"`
}

// DBConfig contains database connection configuration.
type DBConfig struct {
	FileName string `yaml:"file_name"`
	// Host     string `yaml:"host"`
	// User     string `yaml:"user"`
	// Password string `yaml:"password"`
	// Name     string `yaml:"name"`
}

// Port generic configuration for simple cases when only a port is required.
type Port struct {
	Port uint64 `yaml:"port"`
}

// DepsDev configuration.
type DepsDev struct {
	HostGRPC string `yaml:"host_grpc"`
	HostREST string `yaml:"host_rest"`
}

// New load a configuration from specified file.
func New(file string) (*Config, error) {
	conf := Config{}

	raw, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return nil, fmt.Errorf("unable to read config file %s, %w", file, err)
	}

	err = yaml.Unmarshal(raw, &conf)
	if err != nil {
		return nil, fmt.Errorf("unable to read config as YML: %w", err)
	}

	log := slog.Default()

	logLevel, err := parseLogLevel(conf.LogLevel)
	if err != nil {
		log.Warn(fmt.Sprintf("%s is not a valid log-level, defaulting to info", conf.LogLevel))
	}

	// create a new handler with the specified level
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})
	slog.SetDefault(slog.New(handler))

	return &conf, nil
}

func parseLogLevel(level string) (slog.Level, error) {
	switch level {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid log level: %s", level)
	}
}
