package main

import (
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql" // MariaDB/MySQL driver
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Suggestion struct {
	IDSuggestion     int    `gorm:"column:idSuggestion;primaryKey"`
	IDSuggestionType int    `gorm:"column:idSuggestionType"`
	IDUniqueID       int    `gorm:"column:idUniqueID"`
	IDProfile        int    `gorm:"column:idProfile"`
	Suggestion       string `gorm:"column:suggestion"`
	Active           bool   `gorm:"column:active"`
	Confidence       int    `gorm:"column:confidence"`
	LastUpdated      string `gorm:"column:last_updated"`
}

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
	mariaDB, err := gorm.Open(mysql.Open(mariaDSN), &gorm.Config{})

	if err != nil {
		log.Fatalf("MariaDB connection error: %v", err)
	}

	// Connect to SQLite
	sqliteDSN := "./csprofessors.db"
	sqliteDB, err := gorm.Open(sqlite.Open(sqliteDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("SQLite connection error: %v", err)
	}

	var suggestions []Suggestion
	if err := mariaDB.Table("Suggestions").Find(&suggestions).Error; err != nil {
		log.Fatalf("Failed to retrieve suggestions: %v", err)
	}
	fmt.Printf("Found %d suggestions in MariaDB\n", len(suggestions))

	if err := sqliteDB.AutoMigrate(&Suggestion{}); err != nil {
		log.Fatalf("Failed to migrate Suggestion model: %v", err)
	}

	for _, s := range suggestions {
		if err := sqliteDB.Create(&s).Error; err != nil {
			log.Fatalf("Failed to insert suggestion: %v", err)
		}
	}

	fmt.Println("Successfully migrated and inserted suggestions into SQLite")

}
