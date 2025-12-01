package dbtools

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const batchSize = 1000

func MigrateTable[T any](src *gorm.DB, dest *gorm.DB, tableName, timeField string, lastMigrationTime time.Time) error {
	var model T
	if err := dest.AutoMigrate(&model); err != nil {
		return fmt.Errorf("failed to auto migrate table %s: %w", tableName, err)
	}

	tx := dest.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var totalCount int64
	query := src.Table(tableName)
	if timeField != "" {
		query = query.Where(fmt.Sprintf("%s > ?", timeField), lastMigrationTime.Format(time.RFC3339))
	}

	if err := query.Count(&totalCount).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to count records: %w", err)
	}

	if totalCount == 0 {
		tx.Commit()
		return nil
	}

	offset := 0
	for {
		var records []T
		if err := query.Offset(offset).Limit(batchSize).Find(&records).Error; err != nil {
			tx.Rollback()
			return err
		}
		if len(records) == 0 {
			break
		}

		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(records, 100).Error; err != nil {
			tx.Rollback()
			return err
		}

		offset += len(records)
		if int64(offset) >= totalCount {
			break
		}
	}

	return tx.Commit().Error
}
