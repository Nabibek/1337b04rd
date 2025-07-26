package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type DBExecutor interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

type SqlDB struct {
	*sql.DB
}

func (s *SqlDB) QueryRow(query string, args ...interface{}) *sql.Row {
	return s.DB.QueryRow(query, args)
}

func (s *SqlDB) Exec(query string, args ...interface{}) (sql.Result, error) {
	return s.DB.Exec(query, args)
}

func (s *SqlDB) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return s.DB.Query(query, args)
}

type PostgresRepo struct {
	db DBExecutor
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{
		db: &SqlDB{db},
	}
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

	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	fmt.Println("Successfully connected!")
	return db
}
