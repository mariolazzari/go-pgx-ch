package main

import (
	"context"
	"log"

	"github.com/mariolazzari/go-pgx-ch/config"
	"github.com/mariolazzari/go-pgx-ch/db"
)

func main() {
	// app config
	appCfg := config.LoadConfig()
	// app context
	ctx := context.Background()
	// db connection
	pool, err := db.ConnectDB(ctx, appCfg.DB_URL)
	if err != nil {
		log.Fatalf("Database connection error: %s", err.Error())
	}
	defer pool.Close()

}
