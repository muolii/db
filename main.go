package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"drafty/dbtools"
)

func main() {
	snapshotMode := flag.Bool("snapshot", false, "Generate CSV snapshot instead of running migrations")
	snapshotTime := flag.String("time", "", "RFC3339 timestamp for snapshot (required with --snapshot)")
	discrepancyMode := flag.Bool("discrepancy", false, "Analyze snapshot.csv for data quality issues")
	flag.Parse()

	if *snapshotMode {
		if *snapshotTime == "" {
			log.Fatal("--time is required with --snapshot")
		}
		target, err := time.Parse(time.RFC3339, *snapshotTime)
		if err != nil {
			log.Fatalf("Invalid timestamp format: %v", err)
		}

		sqliteDB, err := gorm.Open(sqlite.Open("./csprofessors.db"), &gorm.Config{})
		if err != nil {
			log.Fatalf("SQLite connection error: %v", err)
		}

		if err := dbtools.GenerateSnapshotCSV(sqliteDB, target); err != nil {
			log.Fatalf("Snapshot generation failed: %v", err)
		}

		fmt.Println("Snapshot written to snapshot.csv")
		fmt.Println("Source metadata written to snapshot_source.csv")
		return
	}

	if *discrepancyMode {
		dbtools.RunDiscrepancyCheck()
		return
	}

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	mariaDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	mariaDB, err := gorm.Open(mysql.Open(mariaDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("MariaDB connection error: %v", err)
	}

	sqliteDB, err := gorm.Open(sqlite.Open("./csprofessors.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("SQLite connection error: %v", err)
	}

	lastMigrationTime := dbtools.GetLastMigrationTime()

	tables := []struct {
		name      string
		timeField string
		migrate   func(time.Time) error
	}{
		{"Suggestions", "last_updated", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Suggestion](mariaDB, sqliteDB, "Suggestions", "last_updated", t)
		}},
		{"Interaction", "timestamp", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Interaction](mariaDB, sqliteDB, "Interaction", "timestamp", t)
		}},
		{"Edit", "", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Edit](mariaDB, sqliteDB, "Edit", "", t)
		}},
		{"Edit_DelRow", "", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Edit_DelRow](mariaDB, sqliteDB, "Edit_DelRow", "", t)
		}},
		{"Edit_NewRow", "", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Edit_NewRow](mariaDB, sqliteDB, "Edit_NewRow", "", t)
		}},
		{"Edit_Suggestion", "", func(t time.Time) error {
			return dbtools.MigrateTable[dbtools.Edit_Suggestion](mariaDB, sqliteDB, "Edit_Suggestion", "", t)
		}},
	}

	for _, table := range tables {
		log.Printf("Migrating %s since %s", table.name, lastMigrationTime.Format(time.RFC3339))
		if err := table.migrate(lastMigrationTime); err != nil {
			log.Fatalf("Migration of %s failed: %v", table.name, err)
		}
	}

	dbtools.LogUpdate()
	fmt.Println("Successfully completed database migration")
}
