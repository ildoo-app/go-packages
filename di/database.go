package di

import (
	"fmt"

	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/lifecycle"
	"github.com/ildoo-app/go-packages/logger"
	"github.com/ildoo-app/go-packages/postgres"
)

var DatabaseProvider = wire.NewSet(
	NewPostgresConfig,
	NewPostgresDB,
	wire.Bind(new(postgres.DBTX), new(*postgres.DB)),
)

func NewPostgresConfig(cfg config.PostgreSQL) *postgres.Config {
	return &postgres.Config{
		Host:     cfg.Host,
		Port:     uint16(cfg.Port),
		User:     cfg.User,
		Password: cfg.Password,
		Database: cfg.DBName,
	}
}

func NewPostgresDB(boot lifecycle.BootContext, cfg *postgres.Config, log logger.Logger) (*postgres.DB, func(), error) {
	db, err := postgres.New(boot.Context(), cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create postgres db: %w", err)
	}

	return db, func() {
		log.Info("Closing postgres db...")
		db.Close()
	}, nil
}
