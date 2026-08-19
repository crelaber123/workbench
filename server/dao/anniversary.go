package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/model"
)

func ListAnniversaries(userID int64) ([]model.Anniversary, error) {
	var rows []model.Anniversary
	err := database.DB().Unscoped().Model(&model.Anniversary{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Order("id DESC").Find(&rows).Error
	return rows, err
}

func GetAnniversary(userID, id int64) (*model.Anniversary, error) {
	var a model.Anniversary
	err := database.DB().Unscoped().Model(&model.Anniversary{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func CreateAnniversary(a *model.Anniversary) error {
	return database.DB().Create(a).Error
}

func UpdateAnniversary(userID int64, a *model.Anniversary) error {
	return database.DB().Unscoped().Model(&model.Anniversary{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", a.ID, userID).
		Updates(map[string]any{
			"title":       a.Title,
			"event_on":    a.EventOn.Format("2006-01-02"),
			"cycle":       a.Cycle,
			"remind_days": a.RemindDays,
			"note":        a.Note,
		}).Error
}

func SoftDeleteAnniversary(userID, id int64) error {
	now := time.Now().Unix()
	return database.DB().Unscoped().Model(&model.Anniversary{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", now).Error
}
