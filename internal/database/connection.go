package database

import (
	"database/sql"
	"fmt"

	"go-automation-platform/internal/env"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDatabase() error {

	host := env.GetString("DB_HOST", "localhost")
	port := env.GetString("DB_PORT", "5433")
	user := env.GetString("DB_USER", "postgres")
	password := env.GetString("DB_PASSWORD", "1234")
	dbname := env.GetString("DB_NAME", "automation_platform")

	connectionString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host,
		port,
		user,
		password,
		dbname,
	)

	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	DB = db

	fmt.Println("Database connected successfully")

	return nil
}
