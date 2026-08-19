package model

import "time"

type ToolUsage struct {
	ID     int64     `gorm:"primaryKey" json:"id"`
	UserID int64     `json:"userId"`
	Tool   string    `json:"tool"`
	UsedAt time.Time `json:"usedAt"`
}

func (ToolUsage) TableName() string { return "wb_tool_usage" }
