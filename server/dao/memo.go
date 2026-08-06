package dao

import (
	"time"

	"gorm.io/gorm"

	"workbench/server/internal/database"
	"workbench/server/internal/paging"
	"workbench/server/model"
)

func ListMemos(cursor int64) ([]model.Memo, error) {
	var rows []model.Memo
	db := database.DB().Unscoped().Model(&model.Memo{}).Where("deleted_at = 0")
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("is_pinned DESC, id DESC").Limit(paging.ListLimit).
		Preload("Tags", "deleted_at = 0").Find(&rows).Error
	return rows, err
}

func SearchMemos(q string, cursor int64) ([]model.Memo, error) {
	var rows []model.Memo
	like := "%" + q + "%"
	db := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0").
		Where("title LIKE ? OR body LIKE ?", like, like)
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("id DESC").Limit(paging.ListLimit).
		Preload("Tags", "deleted_at = 0").Find(&rows).Error
	return rows, err
}

func GetMemo(id int64) (*model.Memo, error) {
	var m model.Memo
	err := database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND deleted_at = 0", id).
		Preload("Tags", "deleted_at = 0").
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func CreateMemo(m *model.Memo) error {
	return database.DB().Create(m).Error
}

func UpdateMemoFields(m *model.Memo) error {
	return database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND deleted_at = 0", m.ID).
		Updates(map[string]any{
			"title":     m.Title,
			"body":      m.Body,
			"is_todo":   m.IsTodo,
			"is_done":   m.IsDone,
			"is_pinned": m.IsPinned,
		}).Error
}

func SoftDeleteMemo(id int64) error {
	return database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("deleted_at", time.Now().Unix()).Error
}

func ReplaceMemoTags(memoID int64, tagNames []string) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("memo_id = ?", memoID).Delete(&model.MemoTag{}).Error; err != nil {
			return err
		}
		for _, name := range tagNames {
			name = trimTag(name)
			if name == "" {
				continue
			}
			var tag model.Tag
			if err := tx.Unscoped().Where("name = ? AND deleted_at = 0", name).FirstOrCreate(&tag, model.Tag{Name: name}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.MemoTag{MemoID: memoID, TagID: tag.ID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ListOpenTodos(limit int) ([]model.Memo, error) {
	var rows []model.Memo
	err := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0 AND is_todo = 1 AND is_done = 0").
		Order("is_pinned DESC, updated_at DESC, id DESC").
		Limit(limit).Find(&rows).Error
	return rows, err
}

func trimTag(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
