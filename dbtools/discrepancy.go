package dbtools

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

type ApiRequest struct {
	Name string `json:"name"`
}

type ApiResponse struct {
	Suggestion string  `json:"suggestion"`
	Score      float64 `json:"score"`
	BestMatch  string  `json:"best_match"`
	Error      string  `json:"error"`
}

type Discrepancy struct {
	RowNumber  int
	CSVRow     []string
	ColumnName string
	Found      string
	Message    string
}

type ProcessedDiscrepancy struct {
	Type      string // "FIX", "CHECK", "ERROR"
	Category  string // "duplicate", "joinyear", "shortname", "unrecognized", "other"
	RowNumber int
	Line      string
	Score     float64 // For sorting FIX items by score
}

var knownInstitutionsList []string
var apiClient *resty.Client

func RunDiscrepancyCheck() {
	var err error
	log.Println("Starting discrepancy check...")

	// API Client Setup
	apiClient = resty.New()
	apiClient.SetBaseURL("http://127.0.0.1:5000")

	log.Println("Connecting to Python API...")
	_, err = apiClient.R().SetBody(map[string]string{"name": "test"}).Post("/predict")
	if err != nil {
		log.Fatalf("Error: Cannot connect to api.py\n%v", err)
	}
	log.Println("Python API Connected.")

	// Load Known List
	knownInstitutionsList, err = loadKnownInstitutions("known_institutions.txt")
	if err != nil {
		log.Fatalf("Error loading known_institutions.txt: %v", err)
	}
	knownSet := make(map[string]bool)
	for _, u := range knownInstitutionsList {
		knownSet[u] = true
	}

	// Open CSV
	file, err := os.Open("snapshot.csv")
	if err != nil {
		log.Fatalf("Error opening snapshot.csv: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Error reading CSV: %v", err)
	}

	var discrepancies []Discrepancy
	log.Printf("Processing %d records...", len(records)-1)

	// Pre-scan for Duplicates
	nameRowMap := make(map[string][]int)
	for i, row := range records[1:] {
		if len(row) > 0 {
			name := strings.TrimSpace(row[0])
			if name != "" {
				nameRowMap[name] = append(nameRowMap[name], i+2)
			}
		}
	}

	currentYear := time.Now().Year()

	for i, row := range records[1:] {
		rowNum := i + 2
		if len(row) < 6 {
			continue
		}

		fullname := strings.TrimSpace(row[0])
		joinYearStr := strings.TrimSpace(row[2])

		// Fullname Logic Checks
		if len(fullname) < 3 {
			discrepancies = append(discrepancies, Discrepancy{
				RowNumber:  rowNum,
				ColumnName: "fullname",
				Found:      fullname,
				Message:    fmt.Sprintf("Name '%s' is suspiciously short. Please check.", fullname),
			})
		}

		// Check for Duplicates
		if count := len(nameRowMap[fullname]); count > 1 {
			others := []string{}
			for _, r := range nameRowMap[fullname] {
				if r != rowNum {
					others = append(others, strconv.Itoa(r))
				}
			}
			msg := fmt.Sprintf("Duplicate name '%s' found. Also appears on row(s): %s", fullname, strings.Join(others, ", "))
			discrepancies = append(discrepancies, Discrepancy{
				RowNumber:  rowNum,
				ColumnName: "fullname",
				Found:      fullname,
				Message:    msg,
			})
		}

		// Join Year Logic Check
		if joinYearStr != "" {
			yearInt, err := strconv.Atoi(joinYearStr)
			if err != nil || yearInt < 1900 || yearInt > currentYear+1 {
				discrepancies = append(discrepancies, Discrepancy{
					RowNumber:  rowNum,
					ColumnName: "joinyear",
					Found:      joinYearStr,
					Message:    fmt.Sprintf("Invalid Join Year '%s'. Expected 4-digit year between 1900 and %d.", joinYearStr, currentYear+1),
				})
			}
		}

		// Institution Checks
		checkColumn(row, 1, "university", knownSet, &discrepancies, rowNum)
		checkColumn(row, 4, "bachelors", knownSet, &discrepancies, rowNum)
		checkColumn(row, 5, "doctorate", knownSet, &discrepancies, rowNum)
	}

	log.Printf("Found %d potential issues.", len(discrepancies))
	logDiscrepancies(discrepancies, "discrepancy_report.txt")
}

func checkColumn(row []string, colIdx int, colName string, knownSet map[string]bool, discs *[]Discrepancy, rowNum int) {
	val := strings.TrimSpace(row[colIdx])
	// If value is not empty and NOT in known list - discrepancy
	if val != "" && !knownSet[val] {
		*discs = append(*discs, Discrepancy{
			RowNumber:  rowNum,
			CSVRow:     row,
			ColumnName: colName,
			Found:      val,
			// Message is empty - call the API
		})
	}
}

func loadKnownInstitutions(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func logDiscrepancies(discrepancies []Discrepancy, filename string) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var processed []ProcessedDiscrepancy

	// Process in parallel
	sem := make(chan bool, 20)

	for _, d := range discrepancies {
		wg.Add(1)
		sem <- true
		go func(disc Discrepancy) {
			defer wg.Done()
			defer func() { <-sem }()

			var pd ProcessedDiscrepancy
			pd.RowNumber = disc.RowNumber

			if disc.Message != "" {
				// Determine category from message
				if strings.Contains(disc.Message, "Duplicate") {
					pd.Category = "duplicate"
				} else if strings.Contains(disc.Message, "Join Year") {
					pd.Category = "joinyear"
				} else if strings.Contains(disc.Message, "suspiciously short") {
					pd.Category = "shortname"
				} else {
					pd.Category = "other"
				}
				pd.Type = "CHECK"
				pd.Line = fmt.Sprintf("CHECK: (Row %d) %s", disc.RowNumber, disc.Message)
			} else {
				name := disc.CSVRow[0]
				if name == "" {
					name = "Unknown Name"
				}

				resp, err := getFixFromAPI(disc.Found)

				if err != nil {
					pd.Type = "ERROR"
					pd.Category = "error"
					pd.Line = fmt.Sprintf("ERROR (Row %d): API failed for '%s': %v", disc.RowNumber, disc.Found, err)
				} else if resp.Suggestion != "N/A" {
					// API found a confident fix
					pd.Type = "FIX"
					pd.Category = "fix"
					pd.Score = resp.Score
					pd.Line = fmt.Sprintf("FIX: Correct %s (Row %d) column '%s' from '%s' to '%s' (Score: %.2f)",
						name, disc.RowNumber, disc.ColumnName, disc.Found, resp.Suggestion, resp.Score)
				} else {
					// API returned "N/A"
					pd.Type = "CHECK"
					pd.Category = "unrecognized"
					bestMatch := resp.BestMatch
					if bestMatch == "" {
						bestMatch = "None"
					}
					pd.Line = fmt.Sprintf("CHECK: %s (Row %d) column '%s' has unrecognized value '%s'. (Best match '%s' score %.2f too low)",
						name, disc.RowNumber, disc.ColumnName, disc.Found, bestMatch, resp.Score)
				}
			}

			mu.Lock()
			processed = append(processed, pd)
			mu.Unlock()
		}(d)
	}

	wg.Wait()

	// Organize and sort the processed discrepancies
	organized := organizeDiscrepancies(processed)

	// Write to file
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Error creating report: %v", err)
	}
	defer file.Close()
	writer := bufio.NewWriter(file)

	writer.WriteString("--- Discrepancy Report ---\n\n")

	// Write organized sections
	if len(organized["FIX"]) > 0 {
		writer.WriteString("=== AUTOMATIC FIXES (Apply these changes) ===\n\n")
		for _, pd := range organized["FIX"] {
			writer.WriteString(pd.Line + "\n\n")
		}
		writer.WriteString("\n")
	}

	if len(organized["CHECK"]) > 0 {
		writer.WriteString("=== MANUAL REVIEW REQUIRED ===\n\n")

		// Group CHECK items by category
		checkCategories := []string{"duplicate", "joinyear", "shortname", "unrecognized", "other"}
		categoryLabels := map[string]string{
			"duplicate":    "Duplicate Names",
			"joinyear":     "Invalid Join Years",
			"shortname":    "Suspiciously Short Names",
			"unrecognized": "Unrecognized Institution Values",
			"other":        "Other Issues",
		}

		for _, cat := range checkCategories {
			var categoryItems []ProcessedDiscrepancy
			for _, pd := range organized["CHECK"] {
				if pd.Category == cat {
					categoryItems = append(categoryItems, pd)
				}
			}
			if len(categoryItems) > 0 {
				writer.WriteString(fmt.Sprintf("--- %s ---\n\n", categoryLabels[cat]))
				for _, pd := range categoryItems {
					writer.WriteString(pd.Line + "\n\n")
				}
				writer.WriteString("\n")
			}
		}
	}

	if len(organized["ERROR"]) > 0 {
		writer.WriteString("=== ERRORS (API Failures) ===\n\n")
		for _, pd := range organized["ERROR"] {
			writer.WriteString(pd.Line + "\n\n")
		}
	}

	writer.Flush()
	log.Printf("Report generated: %s", filename)
}

func organizeDiscrepancies(processed []ProcessedDiscrepancy) map[string][]ProcessedDiscrepancy {
	organized := make(map[string][]ProcessedDiscrepancy)

	// Separate by type
	for _, pd := range processed {
		organized[pd.Type] = append(organized[pd.Type], pd)
	}

	// Sort FIX items by score (descending) then row number
	sort.Slice(organized["FIX"], func(i, j int) bool {
		if organized["FIX"][i].Score != organized["FIX"][j].Score {
			return organized["FIX"][i].Score > organized["FIX"][j].Score
		}
		return organized["FIX"][i].RowNumber < organized["FIX"][j].RowNumber
	})

	// Sort CHECK items by category priority, then row number
	checkCategories := map[string]int{
		"duplicate":    1,
		"joinyear":     2,
		"shortname":    3,
		"unrecognized": 4,
		"other":        5,
	}
	sort.Slice(organized["CHECK"], func(i, j int) bool {
		catI := checkCategories[organized["CHECK"][i].Category]
		catJ := checkCategories[organized["CHECK"][j].Category]
		if catI != catJ {
			return catI < catJ
		}
		return organized["CHECK"][i].RowNumber < organized["CHECK"][j].RowNumber
	})

	// Sort ERROR items by row number
	sort.Slice(organized["ERROR"], func(i, j int) bool {
		return organized["ERROR"][i].RowNumber < organized["ERROR"][j].RowNumber
	})

	return organized
}

func getFixFromAPI(name string) (*ApiResponse, error) {
	respBody := &ApiResponse{}
	resp, err := apiClient.R().
		SetBody(ApiRequest{Name: name}).
		SetResult(respBody).
		Post("/predict")

	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("API Error: %s", resp.Status())
	}
	return respBody, nil
}
