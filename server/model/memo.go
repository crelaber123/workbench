package model

import "time"

type Memo struct {
	ID         int64       `gorm:"primaryKey" json:"id"`
	UserID     int64       `json:"userId"`
	FolderID   int64       `json:"folderId"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	IsTodo     int8        `json:"isTodo"`
	IsDone     int8        `json:"isDone"`
	IsPinned   int8        `json:"isPinned"`
	ArchivedAt *time.Time  `json:"archivedAt,omitempty"`
	DeletedAt  int64       `json:"-"`
	CreatedAt  time.Time   `json:"createdAt"`
	UpdatedAt  time.Time   `json:"updatedAt"`
	Tags       []Tag       `gorm:"many2many:wb_memo_tag;" json:"tags,omitempty"`
	Folder     *MemoFolder `gorm:"foreignKey:FolderID" json:"folder,omitempty"`
}

func (Memo) TableName() string { return "wb_memo" }

type Tag struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	Name      string    `json:"name"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Tag) TableName() string { return "wb_tag" }

type MemoTag struct {
	MemoID int64 `gorm:"primaryKey" json:"memoId"`
	TagID  int64 `gorm:"primaryKey" json:"tagId"`
}

func (MemoTag) TableName() string { return "wb_memo_tag" }

type MemoFolder struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `json:"userId"`
	ParentID  int64     `json:"parentId"`
	Name      string    `json:"name"`
	Sort      int       `json:"sort"`
	DeletedAt int64     `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (MemoFolder) TableName() string { return "wb_memo_folder" }
