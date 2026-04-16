package main

// Connection pooling is a technique used to manage and reuse database connections efficiently.
// In Go, you don't need a separate connection pool library for many databases because it's built into the standard database/sql package and database drivers.
// Received Request => take connection from pool => Execute Query => return connection to pool.

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	// _ "github.com/lib/pq"          // PostgreSQL driver
	// _ "github.com/mattn/go-sqlite3" // SQLite driver
)

func main() {
	// Connection string
	connectionString := "user:password@tcp(localhost:3306)/dbname?parseTime=true"

	// Open database connection (doesn't actually open connections yet)
	db, err := sql.Open("mysql", connectionString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Configure connection pool settings
	db.SetMaxOpenConns(25)                 // Maximum open connections
	db.SetMaxIdleConns(5)                  // Maximum idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum connection lifetime
	db.SetConnMaxIdleTime(2 * time.Minute) // Maximum idle time

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database connected with pooling configured!")

	// Use the database
	rows, err := db.Query("SELECT id, name FROM users WHERE active = ?", true)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Process results...
}
