package di

import (
	"net/http"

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

// ProvideNoExtraRoutes returns the default extra HTTP routes mounted alongside
// the Connect service handler. Despite the name, it always includes /health.
func ProvideNoExtraRoutes() []server.Route {
	return []server.Route{
		{
			Path: "/health",
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		},
	}
}
