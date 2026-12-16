// Package logging provides application logging and lifecycle integration.
package logging

import (
	"context"
	"errors"
	"fmt"
	"syscall"

	"github.com/tiltful/go-template/internal/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New creates a logger configured for the selected environment.
func New(cfg config.Config) (*zap.Logger, error) {
	var encoder zap.Config
	if cfg.Environment == "production" || cfg.Logging.Encoding == "json" {
		encoder = zap.NewProductionConfig()
	} else {
		encoder = zap.NewDevelopmentConfig()
	}

	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Logging.Level)); err != nil {
		return nil, fmt.Errorf("parse log level: %w", err)
	}
	encoder.Level = zap.NewAtomicLevelAt(level)
	encoder.DisableStacktrace = cfg.Environment != "development"

	logger, err := encoder.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}
	return logger, nil
}

// RegisterLifecycle flushes the logger during application shutdown.
func RegisterLifecycle(lc fx.Lifecycle, logger *zap.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			if err := logger.Sync(); err != nil && !errors.Is(err, syscall.EINVAL) {
				return err
			}
			return nil
		},
	})
}
