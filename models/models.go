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
