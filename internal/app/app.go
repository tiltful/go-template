package app

import (
	"github.com/tiltful/go-template/internal/config"
	"github.com/tiltful/go-template/internal/httpserver"
	"github.com/tiltful/go-template/internal/logging"
	"go.uber.org/fx"
)

// New builds the application. Fx stays at the composition root.
func New() *fx.App {
	return fx.New(
		fx.Provide(config.Load, logging.New, httpserver.NewRouter, httpserver.NewServer),
		fx.Invoke(logging.RegisterLifecycle, httpserver.RegisterLifecycle),
	)
}
