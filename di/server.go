package di

import (
	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/server"
)

var ServerProvider = wire.NewSet(
	NewServerConfig,
	ProvideNoExtraRoutes,
	server.New,
)

func NewServerConfig(cfg config.Server) *server.Config {
	return &server.Config{
		Port:            cfg.Port,
		ShutdownTimeout: cfg.ShutdownTimeout,
	}
}

func ProvideNoExtraRoutes() []server.Route {
	return nil
}
