package service

import (
	"errors"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type AnniversarySoonItem struct {
	Anniversary model.Anniversary `json:"anniversary"`
	NextOn      string            `json:"nextOn"`
	DaysLeft    int               `json:"daysLeft"`
}

func nextAnniversaryDate(a model.Anniversary, today time.Time) (time.Time, bool) {
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	event := time.Date(a.EventOn.Year(), a.EventOn.Month(), a.EventOn.Day(), 0, 0, 0, 0, today.Location())
	switch a.Cycle {
	case "yearly":
		next := time.Date(today.Year(), event.Month(), event.Day(), 0, 0, 0, 0, today.Location())
		if next.Before(today) {
			next = time.Date(today.Year()+1, event.Month(), event.Day(), 0, 0, 0, 0, today.Location())
		}
		return next, true
	default: // once
		if event.Before(today) {
			return time.Time{}, false
		}
		return event, true
	}
}

func ListAnniversaries(userID int64) ([]model.Anniversary, int, error) {
	rows, err := dao.ListAnniversaries(userID)
	if err != nil {
		return nil, apierr.CodeAnniversaryListFailed, err
	}
	if rows == nil {
		rows = []model.Anniversary{}
	}
	return rows, 0, nil
}

func ListAnniversariesSoon(userID int64, within int) ([]AnniversarySoonItem, int, error) {
	if within <= 0 {
		within = 30
	}
	rows, err := dao.ListAnniversaries(userID)
	if err != nil {
		return nil, apierr.CodeAnniversaryListFailed, err
	}
	today := time.Now()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	out := make([]AnniversarySoonItem, 0)
	for _, a := range rows {
		next, ok := nextAnniversaryDate(a, today)
		if !ok {
			continue
		}
		daysLeft := int(next.Sub(today).Hours() / 24)
		remind := a.RemindDays
		if remind < 0 {
			remind = 0
		}
		// include if within remind window or within query window (use max)
		window := within
		if remind > window {
			window = remind
		}
		if daysLeft > window {
			continue
		}
		out = append(out, AnniversarySoonItem{
			Anniversary: a,
			NextOn:      next.Format("2006-01-02"),
			DaysLeft:    daysLeft,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DaysLeft != out[j].DaysLeft {
			return out[i].DaysLeft < out[j].DaysLeft
		}
		return out[i].Anniversary.ID > out[j].Anniversary.ID
	})
	return out, 0, nil
}

func CreateAnniversary(userID int64, title, eventOn, cycle string, remindDays int, note string) (*model.Anniversary, int, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, apierr.CodeAnniversaryInvalid, errors.New("title required")
	}
	if cycle == "" {
		cycle = "once"
	}
	if cycle != "once" && cycle != "yearly" {
		return nil, apierr.CodeAnniversaryInvalid, errors.New("invalid cycle")
	}
	day, err := parseDay(eventOn)
	if err != nil {
		return nil, apierr.CodeAnniversaryInvalid, err
	}
	if remindDays < 0 {
		remindDays = 7
	}
	a := &model.Anniversary{
		UserID:     userID,
		Title:      title,
		EventOn:    day,
		Cycle:      cycle,
		RemindDays: remindDays,
		Note:       note,
	}
	if err := dao.CreateAnniversary(a); err != nil {
		return nil, apierr.CodeAnniversaryCreateFailed, err
	}
	return a, 0, nil
}

func UpdateAnniversary(userID, id int64, title, eventOn, cycle *string, remindDays *int, note *string) (*model.Anniversary, int, error) {
	a, err := dao.GetAnniversary(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeAnniversaryNotFound, err
		}
		return nil, apierr.CodeAnniversaryUpdateFailed, err
	}
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return nil, apierr.CodeAnniversaryInvalid, errors.New("title required")
		}
		a.Title = t
	}
	if eventOn != nil {
		day, err := parseDay(*eventOn)
		if err != nil {
			return nil, apierr.CodeAnniversaryInvalid, err
		}
		a.EventOn = day
	}
	if cycle != nil {
		if *cycle != "once" && *cycle != "yearly" {
			return nil, apierr.CodeAnniversaryInvalid, errors.New("invalid cycle")
		}
		a.Cycle = *cycle
	}
	if remindDays != nil {
		if *remindDays < 0 {
			return nil, apierr.CodeAnniversaryInvalid, errors.New("invalid remindDays")
		}
		a.RemindDays = *remindDays
	}
	if note != nil {
		a.Note = *note
	}
	if err := dao.UpdateAnniversary(userID, a); err != nil {
		return nil, apierr.CodeAnniversaryUpdateFailed, err
	}
	return a, 0, nil
}

func DeleteAnniversary(userID, id int64) (int, error) {
	if _, err := dao.GetAnniversary(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeAnniversaryNotFound, err
		}
		return apierr.CodeAnniversaryDeleteFailed, err
	}
	if err := dao.SoftDeleteAnniversary(userID, id); err != nil {
		return apierr.CodeAnniversaryDeleteFailed, err
	}
	return 0, nil
}
