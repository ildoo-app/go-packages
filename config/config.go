package config

import "time"

// ServiceName identifies the running service in logs and config.
type ServiceName string

// Server holds HTTP server and process lifecycle settings from YAML.
type Server struct {
	Port            int           `mapstructure:"port"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	GraceTimeout    time.Duration `mapstructure:"grace_timeout"`
}

// Logger holds structured logger settings from YAML.
type Logger struct {
	Level     string `mapstructure:"level"`
	Format    string `mapstructure:"format"`
	AddSource bool   `mapstructure:"add_source"`
}

// PostgreSQL holds PostgreSQL connection settings from YAML.
type PostgreSQL struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

// Database groups database backends.
type Database struct {
	PostgreSQL PostgreSQL `mapstructure:"postgresql"`
}

// NATS holds NATS connection settings from YAML.
type NATS struct {
	URL      string `mapstructure:"url"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

// Redis holds Redis connection settings from YAML.
type Redis struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
}
