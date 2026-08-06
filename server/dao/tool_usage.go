package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/model"
)

func RecordToolUsage(tool string) error {
	return database.DB().Create(&model.ToolUsage{Tool: tool, UsedAt: time.Now()}).Error
}

type ToolCount struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

func FrequentTools(since time.Time, limit int) ([]ToolCount, error) {
	var rows []ToolCount
	err := database.DB().Model(&model.ToolUsage{}).
		Select("tool, COUNT(*) AS count").
		Where("used_at >= ?", since).
		Group("tool").
		Order("count DESC").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}
