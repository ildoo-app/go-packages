package di

import (
	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/lifecycle"
)

var LifecycleProvider = wire.NewSet(
	NewLifecycleConfig,
	lifecycle.New,
	lifecycle.BootContextOf,
)

func NewLifecycleConfig(cfg config.Server) *lifecycle.Config {
	return &lifecycle.Config{
		GraceTimeout: cfg.GraceTimeout,
	}
}
