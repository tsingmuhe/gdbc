package postgres

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string, maxConnections int, idleTimeout time.Duration, maxLifetime time.Duration) (*sql.DB, error) {
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	if _, set := config.RuntimeParams["timezone"]; !set {
		config.RuntimeParams["timezone"] = "UTC"
	}

	c := stdlib.GetConnector(*config)
	pool := sql.OpenDB(c)

	connections := 10
	if maxConnections > 0 {
		connections = maxConnections
	}

	idlTime := 5 * time.Minute
	if idleTimeout > 0 {
		idlTime = idleTimeout
	}

	pool.SetMaxOpenConns(connections)
	pool.SetMaxIdleConns(connections)
	pool.SetConnMaxIdleTime(idlTime)
	pool.SetConnMaxLifetime(maxLifetime)
	return pool, nil
}
