package config

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

// Config is the immutable, validated application configuration.
type Config struct {
	Name        string         `mapstructure:"name" validate:"required"`
	Environment string         `mapstructure:"environment" validate:"required,oneof=development production test"`
	HTTP        HTTPConfig     `mapstructure:"http" validate:"required"`
	Logging     LoggingConfig  `mapstructure:"logging" validate:"required"`
	Database    DatabaseConfig `mapstructure:"database"`
}

// HTTPConfig contains HTTP listener and timeout settings.
type HTTPConfig struct {
	Host         string        `mapstructure:"host" validate:"required"`
	Port         int           `mapstructure:"port" validate:"gte=1,lte=65535"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout" validate:"gt=0"`
	WriteTimeout time.Duration `mapstructure:"write_timeout" validate:"gt=0"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout" validate:"gt=0"`
}

// LoggingConfig contains structured logging settings.
type LoggingConfig struct {
	Level    string `mapstructure:"level" validate:"required,oneof=debug info warn error"`
	Encoding string `mapstructure:"encoding" validate:"required,oneof=console json"`
}

// DatabaseConfig contains optional database connection settings.
type DatabaseConfig struct {
	DSN string `mapstructure:"dsn"`
}

// Validate checks configuration before application startup.
func (c Config) Validate() error {
	if err := validator.New().Struct(c); err != nil {
		return fmt.Errorf("validate configuration: %w", err)
	}
	return nil
}
