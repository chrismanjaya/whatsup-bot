package event

import "database/sql"

// Repository reads the change history. Writing goes through Insert.
type Repository struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repository {
	return &Repository{db: db}
}
