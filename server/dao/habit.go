package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/model"
)

func ListHabits(userID int64, enabledOnly bool) ([]model.Habit, error) {
	var rows []model.Habit
	db := database.DB().Unscoped().Model(&model.Habit{}).
		Where("deleted_at = 0 AND user_id = ?", userID)
	if enabledOnly {
		db = db.Where("enabled = 1")
	}
	err := db.Order("sort DESC, id DESC").Find(&rows).Error
	return rows, err
}

func GetHabit(userID, id int64) (*model.Habit, error) {
	var h model.Habit
	err := database.DB().Unscoped().Model(&model.Habit{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		First(&h).Error
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func CreateHabit(h *model.Habit) error {
	return database.DB().Create(h).Error
}

func UpdateHabit(userID int64, h *model.Habit) error {
	return database.DB().Unscoped().Model(&model.Habit{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", h.ID, userID).
		Updates(map[string]any{
			"name":     h.Name,
			"icon":     h.Icon,
			"freq":     h.Freq,
			"weekdays": h.Weekdays,
			"target":   h.Target,
			"sort":     h.Sort,
			"enabled":  h.Enabled,
			"note":     h.Note,
		}).Error
}

func SoftDeleteHabit(userID, id int64) error {
	now := time.Now().Unix()
	return database.DB().Unscoped().Model(&model.Habit{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", now).Error
}

func GetHabitLog(userID, habitID int64, day time.Time) (*model.HabitLog, error) {
	var log model.HabitLog
	err := database.DB().Unscoped().Model(&model.HabitLog{}).
		Where("user_id = ? AND habit_id = ? AND day = ? AND deleted_at = 0", userID, habitID, day.Format("2006-01-02")).
		First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func UpsertHabitLog(userID, habitID int64, day time.Time, count int) error {
	dayStr := day.Format("2006-01-02")
	var existing model.HabitLog
	err := database.DB().Unscoped().Model(&model.HabitLog{}).
		Where("habit_id = ? AND day = ? AND deleted_at = 0", habitID, dayStr).
		First(&existing).Error
	if err == nil {
		return database.DB().Unscoped().Model(&existing).Update("count", count).Error
	}
	return database.DB().Create(&model.HabitLog{
		UserID:  userID,
		HabitID: habitID,
		Day:     day,
		Count:   count,
	}).Error
}

func SoftDeleteHabitLog(userID, habitID int64, day time.Time) error {
	now := time.Now().Unix()
	return database.DB().Unscoped().Model(&model.HabitLog{}).
		Where("user_id = ? AND habit_id = ? AND day = ? AND deleted_at = 0", userID, habitID, day.Format("2006-01-02")).
		Update("deleted_at", now).Error
}

func ListHabitLogsInRange(userID int64, from, to time.Time, habitID int64) ([]model.HabitLog, error) {
	var rows []model.HabitLog
	db := database.DB().Unscoped().Model(&model.HabitLog{}).
		Where("deleted_at = 0 AND user_id = ? AND day >= ? AND day <= ?", userID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if habitID > 0 {
		db = db.Where("habit_id = ?", habitID)
	}
	err := db.Order("day ASC, habit_id ASC").Find(&rows).Error
	return rows, err
}

func ListHabitLogsByHabit(userID, habitID int64, from, to time.Time) ([]model.HabitLog, error) {
	return ListHabitLogsInRange(userID, from, to, habitID)
}
