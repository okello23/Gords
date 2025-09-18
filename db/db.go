package db

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// DB is the global database connection pool
// var DB *sql.DB
var DB *sqlx.DB

// Connect initializes the PostgreSQL connection
func Connect() {
	dsn := "postgres://eafya:68965@localhost:5432/Gords?sslmode=disable"
	var err error
	DB, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}
}
