package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mariolazzari/go-pgx-ch/models"
)

type AuthorRepository struct {
	pool *pgxpool.Pool
}

func NewAuthorRepository(pool *pgxpool.Pool) *AuthorRepository {
	return &AuthorRepository{
		pool: pool,
	}
}

// queries
const (
	addAuthorQry = `INSERT INTO authors(name, email) 
					 VALUES ($1, $2) 
					 ON CONFLICT DO NOTHING
					 RETURNING id;
					`
	getAuthorsQry = `SELECT id, name, email 
					 FROM authors
					`
)

func (a *AuthorRepository) AddAuthor(ctx context.Context, ai models.AuthorInput) (int, error) {
	var id int

	err := a.pool.QueryRow(ctx, addAuthorQry, ai.Name, ai.Email).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, err

}

func (a *AuthorRepository) GetAuthors(ctx context.Context) ([]models.Author, error) {
	rows, err := a.pool.Query(ctx, getAuthorsQry)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var authors []models.Author
	for rows.Next() {
		var author models.Author
		if err := rows.Scan(&author.ID, &author.Name, &author.Email); err != nil {
			return nil, err
		}
		authors = append(authors, author)
	}
	return authors, nil
}
