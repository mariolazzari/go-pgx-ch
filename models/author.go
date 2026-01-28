package models

type Author struct {
	ID    int32
	Name  string
	Email string
}

type AuthorInput struct {
	Name  string
	Email string
}
