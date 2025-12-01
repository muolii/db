package dbtools

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"time"

	"gorm.io/gorm"
)

type snapshotRow struct {
	IDUniqueID     int    `gorm:"column:idUniqueID"`
	SuggestionType int    `gorm:"column:suggestion_type"`
	Suggestion     string `gorm:"column:suggestion"`
}

func GenerateSnapshotCSV(db *gorm.DB, target time.Time) error {
	// First, get all base data from suggestions table
	var baseRecords []snapshotRow
	err := db.Raw(`
		SELECT 
			s.idUniqueID, 
			s.idSuggestionType AS suggestion_type, 
			s.suggestion
		FROM 
			suggestions s
		WHERE 
			s.idSuggestionType IN (1, 2, 7, 9, 3, 5) AND
			s.active = 1`,
	).Scan(&baseRecords).Error
	if err != nil {
		return fmt.Errorf("failed to query base suggestions: %w", err)
	}

	// Then, get any changes made through edits up to the target time
	var changedRecords []snapshotRow
	err = db.Raw(`
		SELECT 
			s.idUniqueID, 
			s.idSuggestionType AS suggestion_type, 
			s.suggestion
		FROM 
			edit_suggestions AS es
		JOIN 
			suggestions s ON s.idSuggestion = es.idSuggestion
		JOIN 
			edits e ON e.idEdit = es.idEdit
		JOIN 
			interactions i ON i.idInteraction = e.idInteraction
		WHERE 
			i.timestamp <= ? AND 
			es.isChosen = 1 AND
			s.idSuggestionType IN (1, 2, 7, 9, 3, 5)`,
		target.Format(time.RFC3339)).
		Scan(&changedRecords).Error
	if err != nil {
		return fmt.Errorf("failed to query suggestion history: %w", err)
	}

	// Combine base records and changed records
	records := append(baseRecords, changedRecords...)

	// Map: suggestionType → column index in CSV
	typeMap := map[int]int{
		1: 0, // FullName
		2: 1, // University
		7: 2, // JoinYear
		9: 3, // Subfield
		3: 4, // Bachelors
		5: 5, // Doctorate
	}

	// idUniqueID → [6]string (actual data)
	rowMap := make(map[int][6]string)
	// idUniqueID → [6]string (source tracking: "base" or "changed")
	sourceMap := make(map[int][6]string)

	// First, populate with base data
	for _, r := range records[:len(baseRecords)] {
		colIdx, ok := typeMap[r.SuggestionType]
		if !ok {
			continue
		}
		row := rowMap[r.IDUniqueID]
		source := sourceMap[r.IDUniqueID]
		row[colIdx] = r.Suggestion
		source[colIdx] = "base"
		rowMap[r.IDUniqueID] = row
		sourceMap[r.IDUniqueID] = source
	}

	// Then, overlay with changed data (this will override base data for the same field)
	for _, r := range records[len(baseRecords):] {
		colIdx, ok := typeMap[r.SuggestionType]
		if !ok {
			continue
		}
		row := rowMap[r.IDUniqueID]
		source := sourceMap[r.IDUniqueID]
		row[colIdx] = r.Suggestion
		source[colIdx] = "changed"
		rowMap[r.IDUniqueID] = row
		sourceMap[r.IDUniqueID] = source
	}

	// Create and write to CSV
	f, err := os.Create("snapshot.csv")
	if err != nil {
		return fmt.Errorf("failed to create snapshot.csv: %w", err)
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	header := []string{"fullname", "university", "joinyear", "subfield", "bachelors", "doctorate"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Convert map to slice for sorting
	type professorRow struct {
		idUniqueID int
		data       [6]string
	}

	var professorRows []professorRow
	for idUniqueID, data := range rowMap {
		professorRows = append(professorRows, professorRow{
			idUniqueID: idUniqueID,
			data:       data,
		})
	}

	// Sort by university name first, then by professor name within each university
	sort.Slice(professorRows, func(i, j int) bool {
		universityI := professorRows[i].data[1] // university
		universityJ := professorRows[j].data[1] // university
		nameI := professorRows[i].data[0]       // fullname
		nameJ := professorRows[j].data[0]       // fullname

		// Handle empty universities by putting them at the end
		if universityI == "" && universityJ == "" {
			// Both universities empty, sort by name
			if nameI == "" && nameJ == "" {
				return false
			}
			if nameI == "" {
				return false
			}
			if nameJ == "" {
				return true
			}
			return nameI < nameJ
		}
		if universityI == "" {
			return false
		}
		if universityJ == "" {
			return true
		}

		// Compare universities first
		if universityI != universityJ {
			return universityI < universityJ
		}

		// Same university, sort by professor name
		if nameI == "" && nameJ == "" {
			return false
		}
		if nameI == "" {
			return false
		}
		if nameJ == "" {
			return true
		}

		return nameI < nameJ
	})

	// Write sorted rows
	for _, professorRow := range professorRows {
		if err := writer.Write(professorRow.data[:]); err != nil {
			return err
		}
	}

	// Create and write source metadata CSV
	sourceFile, err := os.Create("snapshot_source.csv")
	if err != nil {
		return fmt.Errorf("failed to create snapshot_source.csv: %w", err)
	}
	defer sourceFile.Close()

	sourceWriter := csv.NewWriter(sourceFile)
	defer sourceWriter.Flush()

	// Write header for source CSV
	sourceHeader := []string{"fullname_source", "university_source", "joinyear_source", "subfield_source", "bachelors_source", "doctorate_source"}
	if err := sourceWriter.Write(sourceHeader); err != nil {
		return err
	}

	// Write source data in the same order as snapshot
	for _, professorRow := range professorRows {
		sourceRow := sourceMap[professorRow.idUniqueID]
		// Fill empty fields with "base" (they weren't changed, so they're from base)
		for i := range sourceRow {
			if sourceRow[i] == "" {
				sourceRow[i] = "base"
			}
		}
		if err := sourceWriter.Write(sourceRow[:]); err != nil {
			return err
		}
	}

	return nil
}
