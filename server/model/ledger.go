package model

import "time"

type LedgerCategory struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	Sort      int       `json:"sort"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (LedgerCategory) TableName() string { return "wb_ledger_category" }

type LedgerEntry struct {
	ID         int64           `gorm:"primaryKey" json:"id"`
	UserID     int64           `json:"userId"`
	Kind       string          `json:"kind"`
	Amount     int64           `json:"amount"`
	CategoryID int64           `json:"categoryId"`
	OccurredOn time.Time       `gorm:"type:date" json:"occurredOn"`
	Note       string          `json:"note"`
	DeletedAt  int64           `json:"-"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
	Category   *LedgerCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (LedgerEntry) TableName() string { return "wb_ledger_entry" }
