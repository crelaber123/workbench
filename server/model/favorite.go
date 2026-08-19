package model

import "time"

type Favorite struct {
	ID         int64        `gorm:"primaryKey" json:"id"`
	UserID     int64        `json:"userId"`
	Source     string       `json:"source"`
	CategoryID int64        `json:"categoryId"`
	URL        string       `json:"url"`
	Title      string       `json:"title"`
	Summary    string       `json:"summary"`
	CoverURL   string       `json:"coverUrl"`
	RawText    *string      `json:"rawText,omitempty"`
	Note       string       `json:"note"`
	IsStarred  int8         `json:"isStarred"`
	DeletedAt  int64        `json:"-"`
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
	Category   *FavCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags       []FavTag     `gorm:"many2many:wb_favorite_tag;joinForeignKey:FavoriteID;joinReferences:TagID" json:"tags,omitempty"`
}

func (Favorite) TableName() string { return "wb_favorite" }

type FavCategory struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	Name      string    `json:"name"`
	Sort      int       `json:"sort"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (FavCategory) TableName() string { return "wb_fav_category" }

type FavTag struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	Name      string    `json:"name"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (FavTag) TableName() string { return "wb_fav_tag" }

type FavoriteTag struct {
	FavoriteID int64 `gorm:"primaryKey" json:"favoriteId"`
	TagID      int64 `gorm:"primaryKey" json:"tagId"`
}

func (FavoriteTag) TableName() string { return "wb_favorite_tag" }
