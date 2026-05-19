package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)


type Connection interface {
	Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
}



func NewPrimaryPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}

	// defaultMaxConns          = int32(4)
	config.MaxConns = 4
	// defaultMinConns          = int32(0)
	config.MinConns = 1
	// defaultMinIdleConns      = int32(0)
	// defaultMaxConnLifetime   = time.Hour
	config.MaxConnLifetime = 30 * time.Minute
	// defaultMaxConnIdleTime   = time.Minute * 30
	config.MaxConnIdleTime = 5 * time.Minute

	config.MaxConnLifetimeJitter = 5 * time.Minute
	// connConfig.ConnectTimeout = 2 * time.Minute
	config.ConnConfig.ConnectTimeout = 30 * time.Second
	// defaultHealthCheckPeriod = time.Minute
	config.HealthCheckPeriod = 30 * time.Second

	// DefaultQueryExecMode controls the default mode for executing queries. By default pgx uses the extended protocol
	// and automatically prepares and caches prepared statements. However, this may be incompatible with proxies such as
	// PGBouncer. In this case it may be preferable to use [QueryExecModeExec] or [QueryExecModeSimpleProtocol]. The same
	// functionality can be controlled on a per query basis by passing a [QueryExecMode] as the first query argument.

	pool, err := pgxpool.NewWithConfig(ctx, config)
	
	if err != nil {
		return nil, err
	}

	return pool, nil
}
