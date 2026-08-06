package model

import "time"

type Favorite struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Source    string    `json:"source"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	CoverURL  string    `json:"coverUrl"`
	RawText   *string   `json:"rawText,omitempty"`
	Note      string    `json:"note"`
	IsStarred int8      `json:"isStarred"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Favorite) TableName() string { return "wb_favorite" }
