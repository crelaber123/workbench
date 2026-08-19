package model

import "time"

type Anniversary struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	UserID     int64     `json:"userId"`
	Title      string    `json:"title"`
	EventOn    time.Time `gorm:"type:date" json:"eventOn"`
	Cycle      string    `json:"cycle"`
	RemindDays int       `json:"remindDays"`
	Note       string    `json:"note"`
	DeletedAt  int64     `json:"-"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (Anniversary) TableName() string { return "wb_anniversary" }
