package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/internal/paging"
	"workbench/server/model"
)

func ListFavorites(cursor int64, source, q string) ([]model.Favorite, error) {
	var rows []model.Favorite
	db := database.DB().Unscoped().Model(&model.Favorite{}).Where("deleted_at = 0")
	if source != "" {
		db = db.Where("source = ?", source)
	}
	if q != "" {
		like := "%" + q + "%"
		db = db.Where("title LIKE ? OR url LIKE ? OR note LIKE ?", like, like, like)
	}
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("id DESC").Limit(paging.ListLimit).Find(&rows).Error
	return rows, err
}

func GetFavorite(id int64) (*model.Favorite, error) {
	var f model.Favorite
	err := database.DB().Unscoped().Model(&model.Favorite{}).
		Where("id = ? AND deleted_at = 0", id).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func CreateFavorite(f *model.Favorite) error {
	return database.DB().Create(f).Error
}

func UpdateFavorite(f *model.Favorite) error {
	return database.DB().Unscoped().Model(&model.Favorite{}).
		Where("id = ? AND deleted_at = 0", f.ID).
		Updates(map[string]any{
			"title":      f.Title,
			"note":       f.Note,
			"url":        f.URL,
			"cover_url":  f.CoverURL,
			"is_starred": f.IsStarred,
			"source":     f.Source,
		}).Error
}

func SoftDeleteFavorite(id int64) error {
	return database.DB().Unscoped().Model(&model.Favorite{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("deleted_at", time.Now().Unix()).Error
}

func ListRecentFavorites(limit int) ([]model.Favorite, error) {
	var rows []model.Favorite
	err := database.DB().Unscoped().Model(&model.Favorite{}).
		Where("deleted_at = 0").Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
