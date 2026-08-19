package dao

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"workbench/server/internal/database"
	"workbench/server/internal/paging"
	"workbench/server/model"
)

func favPreload(db *gorm.DB) *gorm.DB {
	return db.Preload("Category", "deleted_at = 0").Preload("Tags", "deleted_at = 0")
}

func ListFavorites(userID, cursor int64, source string, categoryID, tagID int64, q string) ([]model.Favorite, error) {
	var rows []model.Favorite
	db := database.DB().Unscoped().Model(&model.Favorite{}).
		Where("wb_favorite.deleted_at = 0 AND wb_favorite.user_id = ?", userID)
	if source != "" {
		db = db.Where("wb_favorite.source = ?", source)
	}
	if categoryID > 0 {
		db = db.Where("wb_favorite.category_id = ?", categoryID)
	}
	if tagID > 0 {
		db = db.Joins("JOIN wb_favorite_tag ft ON ft.favorite_id = wb_favorite.id AND ft.tag_id = ?", tagID)
	}
	if q != "" {
		like := "%" + q + "%"
		db = db.Where("wb_favorite.title LIKE ? OR wb_favorite.url LIKE ? OR wb_favorite.note LIKE ? OR wb_favorite.summary LIKE ?", like, like, like, like)
	}
	if cursor > 0 {
		db = db.Where("wb_favorite.id < ?", cursor)
	}
	err := favPreload(db).Order("wb_favorite.id DESC").Limit(paging.ListLimit).Find(&rows).Error
	return rows, err
}

func GetFavorite(userID, id int64) (*model.Favorite, error) {
	var f model.Favorite
	err := favPreload(database.DB().Unscoped().Model(&model.Favorite{})).
		Where("wb_favorite.id = ? AND wb_favorite.user_id = ? AND wb_favorite.deleted_at = 0", id, userID).
		First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func CreateFavorite(userID int64, f *model.Favorite) error {
	f.UserID = userID
	return database.DB().Create(f).Error
}

func UpdateFavorite(userID int64, f *model.Favorite) error {
	return database.DB().Unscoped().Model(&model.Favorite{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", f.ID, userID).
		Updates(map[string]any{
			"title":       f.Title,
			"summary":     f.Summary,
			"note":        f.Note,
			"url":         f.URL,
			"cover_url":   f.CoverURL,
			"is_starred":  f.IsStarred,
			"source":      f.Source,
			"category_id": f.CategoryID,
		}).Error
}

func ReplaceFavoriteTags(userID, favoriteID int64, tagIDs []int64) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Unscoped().Model(&model.Favorite{}).
			Where("id = ? AND user_id = ? AND deleted_at = 0", favoriteID, userID).
			Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Where("favorite_id = ?", favoriteID).Delete(&model.FavoriteTag{}).Error; err != nil {
			return err
		}
		seen := map[int64]struct{}{}
		for _, id := range tagIDs {
			if id <= 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			var tag model.FavTag
			if err := tx.Unscoped().Model(&model.FavTag{}).
				Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
				First(&tag).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.FavoriteTag{FavoriteID: favoriteID, TagID: id}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func SoftDeleteFavorite(userID, id int64) error {
	return database.DB().Unscoped().Model(&model.Favorite{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", time.Now().Unix()).Error
}

func ListRecentFavorites(userID int64, limit int) ([]model.Favorite, error) {
	var rows []model.Favorite
	err := favPreload(database.DB().Unscoped().Model(&model.Favorite{})).
		Where("wb_favorite.deleted_at = 0 AND wb_favorite.user_id = ?", userID).
		Order("wb_favorite.id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

// --- categories ---

func ListFavCategories(userID int64) ([]model.FavCategory, error) {
	var rows []model.FavCategory
	err := database.DB().Unscoped().Model(&model.FavCategory{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Order("sort DESC, id ASC").Find(&rows).Error
	return rows, err
}

func GetFavCategory(userID, id int64) (*model.FavCategory, error) {
	var c model.FavCategory
	err := database.DB().Unscoped().Model(&model.FavCategory{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateFavCategory(userID int64, c *model.FavCategory) error {
	c.UserID = userID
	return database.DB().Create(c).Error
}

func UpdateFavCategory(userID int64, c *model.FavCategory) error {
	return database.DB().Unscoped().Model(&model.FavCategory{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", c.ID, userID).
		Updates(map[string]any{"name": c.Name, "sort": c.Sort}).Error
}

func SoftDeleteFavCategory(userID, id int64) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Model(&model.FavCategory{}).
			Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
			Update("deleted_at", time.Now().Unix()).Error; err != nil {
			return err
		}
		return tx.Unscoped().Model(&model.Favorite{}).
			Where("user_id = ? AND category_id = ? AND deleted_at = 0", userID, id).
			Update("category_id", 0).Error
	})
}

// --- tags ---

func ListFavTags(userID int64) ([]model.FavTag, error) {
	var rows []model.FavTag
	err := database.DB().Unscoped().Model(&model.FavTag{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Order("id DESC").Find(&rows).Error
	return rows, err
}

func GetFavTag(userID, id int64) (*model.FavTag, error) {
	var t model.FavTag
	err := database.DB().Unscoped().Model(&model.FavTag{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func CreateFavTag(userID int64, t *model.FavTag) error {
	t.UserID = userID
	return database.DB().Create(t).Error
}

func UpdateFavTag(userID int64, t *model.FavTag) error {
	return database.DB().Unscoped().Model(&model.FavTag{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", t.ID, userID).
		Update("name", t.Name).Error
}

func SoftDeleteFavTag(userID, id int64) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		var tag model.FavTag
		if err := tx.Unscoped().Model(&model.FavTag{}).
			Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
			First(&tag).Error; err != nil {
			return err
		}
		if err := tx.Where("tag_id = ?", id).Delete(&model.FavoriteTag{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Model(&model.FavTag{}).
			Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
			Update("deleted_at", time.Now().Unix()).Error
	})
}

func FindOrCreateFavTagByName(userID int64, name string) (*model.FavTag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("empty tag name")
	}
	var t model.FavTag
	err := database.DB().Unscoped().
		Where("user_id = ? AND name = ? AND deleted_at = 0", userID, name).
		First(&t).Error
	if err == nil {
		return &t, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	t = model.FavTag{UserID: userID, Name: name}
	if err := database.DB().Create(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}
