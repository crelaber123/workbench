package model

import "time"

type User struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Status       int8      `json:"status"`
	DeletedAt    int64     `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (User) TableName() string { return "wb_user" }

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	UserStatusEnabled  int8 = 1
	UserStatusDisabled int8 = 0
)
