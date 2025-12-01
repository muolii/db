package dbtools

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const logFile = "db_update.log"
const timeFormat = time.RFC3339

func LogUpdate() {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format(timeFormat)
	logMsg := fmt.Sprintf("MIGRATION_TIMESTAMP=%s\n", timestamp)
	if _, err := f.WriteString(logMsg); err != nil {
		log.Printf("Failed to write to log file: %v", err)
	}
}

func GetLastMigrationTime() time.Time {
	defaultTime := time.Now().AddDate(-10, 0, 0)

	f, err := os.Open(logFile)
	if err != nil {
		return defaultTime
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var lastLine string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MIGRATION_TIMESTAMP=") {
			lastLine = line
		}
	}
	if lastLine == "" {
		return defaultTime
	}

	parts := strings.SplitN(lastLine, "=", 2)
	timestamp, err := time.Parse(timeFormat, parts[1])
	if err != nil {
		return defaultTime
	}

	return timestamp
}
