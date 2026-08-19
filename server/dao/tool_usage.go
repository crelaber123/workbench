package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/model"
)

func RecordToolUsage(userID int64, tool string) error {
	db := database.DB()
	if db == nil {
		return nil
	}
	return db.Create(&model.ToolUsage{UserID: userID, Tool: tool, UsedAt: time.Now()}).Error
}

type ToolCount struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

func FrequentTools(userID int64, since time.Time, limit int) ([]ToolCount, error) {
	var rows []ToolCount
	err := database.DB().Model(&model.ToolUsage{}).
		Select("tool, COUNT(*) AS count").
		Where("user_id = ? AND used_at >= ?", userID, since).
		Group("tool").
		Order("count DESC").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}
