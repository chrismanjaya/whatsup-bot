package transaction

import (
	"database/sql"
	"whatsupbot/internal/domain"
)

type Repository struct {
	db     *sql.DB
	source domain.EventSource
}

// NewRepo returns a repository that logs every change it makes as an event from source.
func NewRepo(db *sql.DB, source domain.EventSource) *Repository {
	return &Repository{db: db, source: source}
}
