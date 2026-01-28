package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ConnectDB initializes a PostgreSQL connection pool using the provided context
// and database URL. It verifies the connection by performing a Ping with a
// bounded timeout to ensure the database is reachable before returning.
//
// The caller is responsible for closing the returned pool by calling Close()
// during application shutdown.
//
// Parameters:
//   - ctx: the parent context controlling the lifecycle of the connection attempt.
//   - dbURL: the PostgreSQL connection string (DSN), e.g.
//     "postgres://user:password@localhost:5432/dbname?sslmode=disable".
//
// Returns:
//   - *pgxpool.Pool: the initialized connection pool ready for queries
//   - error: any connection or ping failure encountered during initialization
func ConnectDB(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	// parse config from DSN
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, err
	}

	// pool tuning
	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.HealthCheckPeriod = 30 * time.Second

	// create pool
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// verify connection
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
