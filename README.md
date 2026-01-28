# Golang - PostgreSQL with PGX in Go: Step-by-Step Tutorial

## Links

[Docs](https://pkg.go.dev/github.com/jackc/pgx/v5)
[Github](https://github.com/jackc/pgx)
[YouTube](https://www.youtube.com/watch?v=LSFCmSQc5R8)

## Setup

```sh
go mod init github.com/mariolazzari/go-pgx-ch
go get github.com/jackc/pgx/v5
go get github.com/joho/godotenv
```

## Database tables

```sql
CREATE TABLE IF NOT EXISTS authors (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS books (
	id SERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	author_id INTEGER REFERENCES authors(id),
	published_year INTEGER,
	genre TEXT
);

CREATE TABLE IF NOT EXISTS members (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT UNIQUE NOT NULL,
	join_date DATE NOT NULL DEFAULT CURRENT_DATE
);
```

### Models

```go
package models

type Author struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Book struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	AuthorID      int    `json:"author_id"`
	PublishedYear int    `json:"published_year"`
	Genre         string `json:"genre"`
}

type Member struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	JoinYear int    `json:"join_year"`
}
```

### Connection pool

```go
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
```

```sh
go mod tidy
air init
air
```

## Exec insert

