package store

import (
	"database/sql"

	"github.com/mambo-dev/afya-handshake/database"
)

type Store struct {
	DB      *sql.DB
	Queries *database.Queries
}

func New(db *sql.DB) *Store {
	return &Store{
		DB:      db,
		Queries: database.New(db),
	}
}
