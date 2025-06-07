package postgres

import (
	"database/sql"
)

type PostgresPostRepository struct {
	db *sql.DB
}
