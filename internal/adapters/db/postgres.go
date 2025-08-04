package db

import (
	"1337b04rd/internal/core/ports"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type PostgresRepo struct {
	db     *sql.DB
	logger ports.Logger
}

func NewPostgresRepo(db *sql.DB, logger ports.Logger) *PostgresRepo {
	return &PostgresRepo{db: db, logger: logger}
}

func Close(database *sql.DB) {
	if database != nil {
		database.Close()
	}
}

func InitDB() *sql.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)
	var err error
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal(err)
	}

	// Ping to test connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	return db
}
