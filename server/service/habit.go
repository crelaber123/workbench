package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type HabitTodayItem struct {
	Habit    model.Habit `json:"habit"`
	Count    int         `json:"count"`
	Done     bool        `json:"done"`
	Streak   int         `json:"streak"`
	DueToday bool        `json:"dueToday"`
}

type HabitCalendarDay struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type HabitStatsResult struct {
	Days          int     `json:"days"`
	DueDays       int     `json:"dueDays"`
	CompletedDays int     `json:"completedDays"`
	Rate          float64 `json:"rate"`
}

func ListHabits(userID int64, enabledOnly bool) ([]model.Habit, int, error) {
	rows, err := dao.ListHabits(userID, enabledOnly)
	if err != nil {
		return nil, apierr.CodeHabitListFailed, err
	}
	if rows == nil {
		rows = []model.Habit{}
	}
	return rows, 0, nil
}

func CreateHabit(userID int64, name, icon, freq string, weekdays int8, target, sort int, enabled int8, note string) (*model.Habit, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.CodeHabitInvalid, errors.New("name required")
	}
	if freq == "" {
		freq = "daily"
	}
	if freq != "daily" && freq != "weekly" {
		return nil, apierr.CodeHabitInvalid, errors.New("invalid freq")
	}
	if target <= 0 {
		target = 1
	}
	if weekdays <= 0 {
		weekdays = 127
	}
	h := &model.Habit{
		UserID:   userID,
		Name:     name,
		Icon:     icon,
		Freq:     freq,
		Weekdays: weekdays,
		Target:   target,
		Sort:     sort,
		Enabled:  enabled,
		Note:     note,
	}
	if err := dao.CreateHabit(h); err != nil {
		return nil, apierr.CodeHabitCreateFailed, err
	}
	return h, 0, nil
}

func UpdateHabit(userID, id int64, name, icon, freq *string, weekdays *int8, target, sort *int, enabled *int8, note *string) (*model.Habit, int, error) {
	h, err := dao.GetHabit(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeHabitNotFound, err
		}
		return nil, apierr.CodeHabitUpdateFailed, err
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, apierr.CodeHabitInvalid, errors.New("name required")
		}
		h.Name = n
	}
	if icon != nil {
		h.Icon = *icon
	}
	if freq != nil {
		if *freq != "daily" && *freq != "weekly" {
			return nil, apierr.CodeHabitInvalid, errors.New("invalid freq")
		}
		h.Freq = *freq
	}
	if weekdays != nil {
		h.Weekdays = *weekdays
	}
	if target != nil {
		if *target <= 0 {
			return nil, apierr.CodeHabitInvalid, errors.New("invalid target")
		}
		h.Target = *target
	}
	if sort != nil {
		h.Sort = *sort
	}
	if enabled != nil {
		h.Enabled = *enabled
	}
	if note != nil {
		h.Note = *note
	}
	if err := dao.UpdateHabit(userID, h); err != nil {
		return nil, apierr.CodeHabitUpdateFailed, err
	}
	return h, 0, nil
}

func DeleteHabit(userID, id int64) (int, error) {
	if _, err := dao.GetHabit(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeHabitNotFound, err
		}
		return apierr.CodeHabitDeleteFailed, err
	}
	if err := dao.SoftDeleteHabit(userID, id); err != nil {
		return apierr.CodeHabitDeleteFailed, err
	}
	return 0, nil
}

func habitDueOn(h model.Habit, day time.Time) bool {
	if h.Enabled != 1 {
		return false
	}
	if h.Freq != "weekly" {
		return true
	}
	// Go Weekday: Sunday=0 ... Saturday=6; our bit: Mon=1<<0 ... Sun=1<<6
	var bit int8
	switch day.Weekday() {
	case time.Monday:
		bit = 1 << 0
	case time.Tuesday:
		bit = 1 << 1
	case time.Wednesday:
		bit = 1 << 2
	case time.Thursday:
		bit = 1 << 3
	case time.Friday:
		bit = 1 << 4
	case time.Saturday:
		bit = 1 << 5
	case time.Sunday:
		bit = 1 << 6
	}
	return h.Weekdays&bit != 0
}

func parseDay(s string) (time.Time, error) {
	if s == "" {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), nil
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	return t, err
}

func CheckHabit(userID, id int64, dayStr string, count int) (*HabitTodayItem, int, error) {
	h, err := dao.GetHabit(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeHabitNotFound, err
		}
		return nil, apierr.CodeHabitCheckFailed, err
	}
	day, err := parseDay(dayStr)
	if err != nil {
		return nil, apierr.CodeHabitInvalid, err
	}
	if count <= 0 {
		count = h.Target
		if count <= 0 {
			count = 1
		}
	}
	if err := dao.UpsertHabitLog(userID, id, day, count); err != nil {
		return nil, apierr.CodeHabitCheckFailed, err
	}
	item := buildHabitTodayItem(*h, day, count)
	return &item, 0, nil
}

func UncheckHabit(userID, id int64, dayStr string) (int, error) {
	if _, err := dao.GetHabit(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeHabitNotFound, err
		}
		return apierr.CodeHabitCheckFailed, err
	}
	day, err := parseDay(dayStr)
	if err != nil {
		return apierr.CodeHabitInvalid, err
	}
	if err := dao.SoftDeleteHabitLog(userID, id, day); err != nil {
		return apierr.CodeHabitCheckFailed, err
	}
	return 0, nil
}

func buildHabitTodayItem(h model.Habit, day time.Time, count int) HabitTodayItem {
	due := habitDueOn(h, day)
	return HabitTodayItem{
		Habit:    h,
		Count:    count,
		Done:     due && count >= h.Target,
		Streak:   calcStreak(h, day),
		DueToday: due,
	}
}

func calcStreak(h model.Habit, end time.Time) int {
	from := end.AddDate(0, 0, -120)
	logs, err := dao.ListHabitLogsByHabit(h.UserID, h.ID, from, end)
	if err != nil {
		return 0
	}
	byDay := map[string]int{}
	for _, l := range logs {
		byDay[l.Day.Format("2006-01-02")] = l.Count
	}
	streak := 0
	for d := end; !d.Before(from); d = d.AddDate(0, 0, -1) {
		if !habitDueOn(h, d) {
			continue
		}
		if byDay[d.Format("2006-01-02")] >= h.Target {
			streak++
			continue
		}
		break
	}
	return streak
}

func HabitsToday(userID int64, day time.Time) ([]HabitTodayItem, error) {
	habits, err := dao.ListHabits(userID, true)
	if err != nil {
		return nil, err
	}
	logs, err := dao.ListHabitLogsInRange(userID, day, day, 0)
	if err != nil {
		return nil, err
	}
	countBy := map[int64]int{}
	for _, l := range logs {
		countBy[l.HabitID] = l.Count
	}
	out := make([]HabitTodayItem, 0, len(habits))
	for _, h := range habits {
		if !habitDueOn(h, day) {
			continue
		}
		c := countBy[h.ID]
		out = append(out, buildHabitTodayItem(h, day, c))
	}
	return out, nil
}

func HabitCalendar(userID int64, month string, habitID int64) ([]HabitCalendarDay, int, error) {
	t, err := time.ParseInLocation("2006-01", month, time.Local)
	if err != nil {
		return nil, apierr.CodeHabitInvalid, err
	}
	from := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	to := from.AddDate(0, 1, -1)
	logs, err := dao.ListHabitLogsInRange(userID, from, to, habitID)
	if err != nil {
		return nil, apierr.CodeHabitListFailed, err
	}
	agg := map[string]int{}
	for _, l := range logs {
		key := l.Day.Format("2006-01-02")
		agg[key] += l.Count
	}
	out := make([]HabitCalendarDay, 0, len(agg))
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		if c, ok := agg[key]; ok {
			out = append(out, HabitCalendarDay{Day: key, Count: c})
		}
	}
	return out, 0, nil
}

func HabitStats(userID, habitID int64, days int) (*HabitStatsResult, int, error) {
	if days <= 0 {
		days = 30
	}
	h, err := dao.GetHabit(userID, habitID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeHabitNotFound, err
		}
		return nil, apierr.CodeHabitListFailed, err
	}
	end := time.Now()
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())
	from := end.AddDate(0, 0, -(days - 1))
	logs, err := dao.ListHabitLogsByHabit(userID, habitID, from, end)
	if err != nil {
		return nil, apierr.CodeHabitListFailed, err
	}
	byDay := map[string]int{}
	for _, l := range logs {
		byDay[l.Day.Format("2006-01-02")] = l.Count
	}
	dueDays, completed := 0, 0
	for d := from; !d.After(end); d = d.AddDate(0, 0, 1) {
		if !habitDueOn(*h, d) {
			continue
		}
		dueDays++
		if byDay[d.Format("2006-01-02")] >= h.Target {
			completed++
		}
	}
	rate := 0.0
	if dueDays > 0 {
		rate = float64(completed) / float64(dueDays)
	}
	return &HabitStatsResult{Days: days, DueDays: dueDays, CompletedDays: completed, Rate: rate}, 0, nil
}
