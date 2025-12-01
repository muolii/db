package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql" // MariaDB driver
	"github.com/joho/godotenv"
)

func main() {
	// Get env credentials
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	mariaDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	// Connect to MariaDB
	mariaDB, err := sql.Open("mysql", mariaDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer mariaDB.Close()

	err = mariaDB.Ping()
	if err != nil {
		log.Fatal(err)
	}

	query := `
		SELECT idSuggestion, suggestion, last_updated
	 	FROM Suggestions
		WHERE active = 1`

	rows, err := mariaDB.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var idSuggestion int
		var suggestion string
		var last_updated string

		err := rows.Scan(&idSuggestion, &suggestion, &last_updated)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("idSuggestion: %d, suggestion: %s, last_updated: %s\n", idSuggestion, suggestion, last_updated)
	}

	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}
}
