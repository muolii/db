# Database Tools (dbtools)

This directory contains various database utilities for managing data migration, snapshots, and data quality analysis.

## Available Tools

### 1. Snapshot Tool (`snapshot.go`)

Generates CSV snapshots of professor data at a specific point in time.

**Usage:**
```bash
go run main.go --snapshot --time=2023-01-01T00:00:00Z
```

**Features:**
- Extracts professor data from suggestions table
- Applies historical edits up to specified timestamp
- Generates sorted CSV output (`snapshot.csv`)
- Handles suggestion types: FullName, University, JoinYear, Subfield, Bachelors, Doctorate

### 2. Migration Tool (`migrate.go`)

Handles database table migration with batch processing and conflict resolution.

**Usage:**
```bash
go run main.go
```

**Features:**
- Generic table migration with type safety
- Batch processing (1000 records per batch)
- Conflict resolution with upsert functionality
- Transaction management with rollback support
- Time-based incremental migration

### 3. Logging Tool (`logging.go`)

Manages migration timestamps and provides logging functionality.

**Features:**
- Tracks last migration time in `db_update.log`
- Provides default fallback times
- RFC3339 timestamp format support

### 4. Data Discrepancy Detection Tool (`discrepancy.go`)

Analyzes CSV files for data quality issues, missing information, and inconsistencies.

**Quick Command:**
```bash
go run main.go --discrepancy
```

**How to Run:**

#### Quick Start 

1. **Run the analysis using command-line flags:**
```bash
cd drafty-llm/db
go run main.go --discrepancy
```

2. **Customize input/output files:**
```bash
go run main.go --discrepancy --input=snapshot.csv --output=my_report.txt
```

**Available flags:**
- `--discrepancy`: Enable discrepancy analysis mode
- `--input=<file>`: Specify input CSV file (default: `snapshot.csv`)
- `--output=<file>`: Specify output report file (default: `discrepancy_report.txt`)

3. **View the results:**
The tool will generate `discrepancy_report.txt` with all detected issues. The console will display:
```
Analysis complete!
Errors: 870, Warnings: 69, Info: 1196, Total: 2135
Report saved to: discrepancy_report.txt
```

#### Requirements

- **Input File**: `snapshot.csv` (or any CSV with the expected format)
  - Must have header row: `fullname,university,joinyear,subfield,bachelors,doctorate`
  - Must be in the same directory as the Go program (or provide full path)

- **Output File**: Text report with detailed findings (path specified in code)


#### Troubleshooting

**Error: "snapshot file does not exist"**
- Ensure `snapshot.csv` is in the same directory as the Go program
- Or provide the full path: `dbtools.AnalyzeSnapshotFile("/path/to/snapshot.csv", "report.txt")`

**Error: "CSV file must have at least a header and one data row"**
- Ensure your CSV file is not empty
- Verify the file is a valid CSV format

**No issues found but you expected some**
- Check that the CSV has the expected column structure
- Verify data actually exists in the file


## Data Models (`models.go`)

Defines the database schema structures:
- `Suggestion`: Core suggestion data
- `Interaction`: User interaction tracking
- `Edit`: Edit operations
- `Edit_DelRow`: Row deletion edits
- `Edit_NewRow`: New row additions
- `Edit_Suggestion`: Suggestion modifications

## File Structure

```
dbtools/
├── discrepancy.go    # Data quality analysis tool
├── logging.go        # Migration logging utilities
├── migrate.go        # Database migration tool
├── models.go         # Database model definitions
└── snapshot.go       # CSV snapshot generation
```

## Dependencies

- `gorm.io/gorm`: ORM for database operations
- `gorm.io/driver/mysql`: MySQL driver
- `gorm.io/driver/sqlite`: SQLite driver
- Standard Go libraries for CSV, file I/O, and time handling

## Integration

All tools work together seamlessly:
- `snapshot.go` generates CSV files that `discrepancy.go` can analyze
- `migrate.go` uses `logging.go` for timestamp tracking
- All tools share common data models from `models.go`
- Consistent error handling and logging patterns across all tools