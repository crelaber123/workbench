package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/internal/paging"
	"workbench/server/model"
)

func CountLedgerCategories(userID int64) (int64, error) {
	var n int64
	err := database.DB().Unscoped().Model(&model.LedgerCategory{}).
		Where("deleted_at = 0 AND user_id = ?", userID).Count(&n).Error
	return n, err
}

func ListLedgerCategories(userID int64, kind string) ([]model.LedgerCategory, error) {
	var rows []model.LedgerCategory
	db := database.DB().Unscoped().Model(&model.LedgerCategory{}).
		Where("deleted_at = 0 AND user_id = ?", userID)
	if kind != "" {
		db = db.Where("kind = ?", kind)
	}
	err := db.Order("sort DESC, id ASC").Find(&rows).Error
	return rows, err
}

func GetLedgerCategory(userID, id int64) (*model.LedgerCategory, error) {
	var c model.LedgerCategory
	err := database.DB().Unscoped().Model(&model.LedgerCategory{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateLedgerCategory(c *model.LedgerCategory) error {
	return database.DB().Create(c).Error
}

func CreateLedgerCategories(rows []model.LedgerCategory) error {
	if len(rows) == 0 {
		return nil
	}
	return database.DB().Create(&rows).Error
}

func UpdateLedgerCategory(userID int64, c *model.LedgerCategory) error {
	return database.DB().Unscoped().Model(&model.LedgerCategory{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", c.ID, userID).
		Updates(map[string]any{
			"kind": c.Kind,
			"name": c.Name,
			"sort": c.Sort,
		}).Error
}

func SoftDeleteLedgerCategory(userID, id int64) error {
	now := time.Now().Unix()
	return database.DB().Unscoped().Model(&model.LedgerCategory{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", now).Error
}

func CountLedgerEntriesByCategory(userID, categoryID int64) (int64, error) {
	var n int64
	err := database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Where("deleted_at = 0 AND user_id = ? AND category_id = ?", userID, categoryID).
		Count(&n).Error
	return n, err
}

func ListLedgerEntries(userID, cursor int64, kind string, categoryID int64, month string) ([]model.LedgerEntry, error) {
	var rows []model.LedgerEntry
	db := database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Where("deleted_at = 0 AND user_id = ?", userID)
	if kind != "" {
		db = db.Where("kind = ?", kind)
	}
	if categoryID > 0 {
		db = db.Where("category_id = ?", categoryID)
	}
	if month != "" {
		db = db.Where("DATE_FORMAT(occurred_on, '%Y-%m') = ?", month)
	}
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("occurred_on DESC, id DESC").Limit(paging.ListLimit).
		Preload("Category", "deleted_at = 0").Find(&rows).Error
	return rows, err
}

func GetLedgerEntry(userID, id int64) (*model.LedgerEntry, error) {
	var e model.LedgerEntry
	err := database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Preload("Category", "deleted_at = 0").
		First(&e).Error
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func CreateLedgerEntry(e *model.LedgerEntry) error {
	return database.DB().Create(e).Error
}

func UpdateLedgerEntry(userID int64, e *model.LedgerEntry) error {
	return database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", e.ID, userID).
		Updates(map[string]any{
			"kind":        e.Kind,
			"amount":      e.Amount,
			"category_id": e.CategoryID,
			"occurred_on": e.OccurredOn.Format("2006-01-02"),
			"note":        e.Note,
		}).Error
}

func SoftDeleteLedgerEntry(userID, id int64) error {
	now := time.Now().Unix()
	return database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", now).Error
}

type LedgerKindSum struct {
	Kind  string
	Total int64
}

type LedgerCatSum struct {
	CategoryID int64
	Kind       string
	Name       string
	Total      int64
}

func SumLedgerByKind(userID int64, month string) ([]LedgerKindSum, error) {
	var rows []LedgerKindSum
	err := database.DB().Unscoped().Model(&model.LedgerEntry{}).
		Select("kind, COALESCE(SUM(amount),0) AS total").
		Where("deleted_at = 0 AND user_id = ? AND DATE_FORMAT(occurred_on, '%Y-%m') = ?", userID, month).
		Group("kind").Scan(&rows).Error
	return rows, err
}

func SumLedgerByCategory(userID int64, month string) ([]LedgerCatSum, error) {
	var rows []LedgerCatSum
	err := database.DB().Unscoped().Table("wb_ledger_entry AS e").
		Select("e.category_id, e.kind, COALESCE(c.name,'') AS name, COALESCE(SUM(e.amount),0) AS total").
		Joins("LEFT JOIN wb_ledger_category AS c ON c.id = e.category_id AND c.deleted_at = 0").
		Where("e.deleted_at = 0 AND e.user_id = ? AND DATE_FORMAT(e.occurred_on, '%Y-%m') = ?", userID, month).
		Group("e.category_id, e.kind, c.name").
		Order("total DESC").
		Scan(&rows).Error
	return rows, err
}
