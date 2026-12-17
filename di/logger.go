package di

import (
	"fmt"

	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/logger"
)

var LoggerProvider = wire.NewSet(
	NewLoggerConfig,
	NewLogger,
)

func NewLoggerConfig(cfg config.Logger, serviceName config.ServiceName) (*logger.Config, error) {
	level, err := logger.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("logger level: %w", err)
	}

	return &logger.Config{
		Level:     level,
		Format:    cfg.Format,
		AddSource: cfg.AddSource,
		Service:   string(serviceName),
	}, nil
}

func NewLogger(cfg *logger.Config) (logger.Logger, error) {
	log, err := logger.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}
	return log, nil
}
