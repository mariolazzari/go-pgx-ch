package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mariolazzari/go-pgx-ch/config"
	"github.com/mariolazzari/go-pgx-ch/db"
	"github.com/mariolazzari/go-pgx-ch/models"
	"github.com/mariolazzari/go-pgx-ch/repositories"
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

	// author repo
	authRepo := repositories.NewAuthorRepository(pool)

	// add new author
	newAuthor := models.AuthorInput{Name: "Mario", Email: "mario@mail.it"}
	id, err := authRepo.AddAuthor(ctx, newAuthor)
	if id > 0 {
		fmt.Println("New author ID:", id)
	} else {
		fmt.Println("Author already created")
	}

	// read authors table
	authors, err := authRepo.GetAuthors(ctx)
	if err != nil {
		log.Printf("Error reading authors: %s", err.Error())
	}
	fmt.Printf("Authors: %v\n", authors)

	// update author
	
}
