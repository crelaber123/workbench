package model

import "time"

type Habit struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	Freq      string    `json:"freq"`
	Weekdays  int8      `json:"weekdays"`
	Target    int       `json:"target"`
	Sort      int       `json:"sort"`
	Enabled   int8      `json:"enabled"`
	Note      string    `json:"note"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Habit) TableName() string { return "wb_habit" }

type HabitLog struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	HabitID   int64     `json:"habitId"`
	Day       time.Time `gorm:"type:date" json:"day"`
	Count     int       `json:"count"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (HabitLog) TableName() string { return "wb_habit_log" }
