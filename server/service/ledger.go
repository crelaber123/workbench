package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/internal/paging"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type LedgerListResult struct {
	List    []model.LedgerEntry `json:"list"`
	HasMore bool                `json:"hasMore"`
}

type LedgerSummaryResult struct {
	Month      string           `json:"month"`
	Income     int64            `json:"income"`
	Expense    int64            `json:"expense"`
	Balance    int64            `json:"balance"`
	ByCategory []LedgerCatBrief `json:"byCategory"`
}

type LedgerCatBrief struct {
	CategoryID int64  `json:"categoryId"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Total      int64  `json:"total"`
}

type LedgerMonthBrief struct {
	Month   string `json:"month"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
}

var defaultLedgerCategories = []struct {
	Kind string
	Name string
	Sort int
}{
	{"expense", "餐饮", 100},
	{"expense", "交通", 90},
	{"expense", "日用", 80},
	{"expense", "住房", 70},
	{"expense", "娱乐", 60},
	{"expense", "医疗", 50},
	{"expense", "其他支出", 10},
	{"income", "工资", 100},
	{"income", "奖金", 90},
	{"income", "其他收入", 10},
}

func EnsureLedgerCategories(userID int64) error {
	n, err := dao.CountLedgerCategories(userID)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	rows := make([]model.LedgerCategory, 0, len(defaultLedgerCategories))
	for _, d := range defaultLedgerCategories {
		rows = append(rows, model.LedgerCategory{
			UserID: userID,
			Kind:   d.Kind,
			Name:   d.Name,
			Sort:   d.Sort,
		})
	}
	return dao.CreateLedgerCategories(rows)
}

func ListLedgerCategories(userID int64, kind string) ([]model.LedgerCategory, int, error) {
	if err := EnsureLedgerCategories(userID); err != nil {
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	rows, err := dao.ListLedgerCategories(userID, kind)
	if err != nil {
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	if rows == nil {
		rows = []model.LedgerCategory{}
	}
	return rows, 0, nil
}

func CreateLedgerCategory(userID int64, kind, name string, sort int) (*model.LedgerCategory, int, error) {
	if err := EnsureLedgerCategories(userID); err != nil {
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	kind = strings.TrimSpace(kind)
	name = strings.TrimSpace(name)
	if name == "" || (kind != "income" && kind != "expense") {
		return nil, apierr.CodeLedgerInvalid, errors.New("invalid category")
	}
	c := &model.LedgerCategory{UserID: userID, Kind: kind, Name: name, Sort: sort}
	if err := dao.CreateLedgerCategory(c); err != nil {
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	return c, 0, nil
}

func UpdateLedgerCategory(userID, id int64, kind, name *string, sort *int) (*model.LedgerCategory, int, error) {
	c, err := dao.GetLedgerCategory(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeLedgerCategoryNotFound, err
		}
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	if kind != nil {
		if *kind != "income" && *kind != "expense" {
			return nil, apierr.CodeLedgerInvalid, errors.New("invalid kind")
		}
		c.Kind = *kind
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, apierr.CodeLedgerInvalid, errors.New("name required")
		}
		c.Name = n
	}
	if sort != nil {
		c.Sort = *sort
	}
	if err := dao.UpdateLedgerCategory(userID, c); err != nil {
		return nil, apierr.CodeLedgerCategoryFailed, err
	}
	return c, 0, nil
}

func DeleteLedgerCategory(userID, id int64) (int, error) {
	if _, err := dao.GetLedgerCategory(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeLedgerCategoryNotFound, err
		}
		return apierr.CodeLedgerCategoryFailed, err
	}
	n, err := dao.CountLedgerEntriesByCategory(userID, id)
	if err != nil {
		return apierr.CodeLedgerCategoryFailed, err
	}
	if n > 0 {
		return apierr.CodeLedgerCategoryInUse, errors.New("category in use")
	}
	if err := dao.SoftDeleteLedgerCategory(userID, id); err != nil {
		return apierr.CodeLedgerCategoryFailed, err
	}
	return 0, nil
}

func ListLedgerEntries(userID, cursor int64, kind string, categoryID int64, month string) (*LedgerListResult, int, error) {
	rows, err := dao.ListLedgerEntries(userID, cursor, kind, categoryID, month)
	if err != nil {
		return nil, apierr.CodeLedgerListFailed, err
	}
	if rows == nil {
		rows = []model.LedgerEntry{}
	}
	return &LedgerListResult{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func CreateLedgerEntry(userID int64, kind string, amount, categoryID int64, occurredOn, note string) (*model.LedgerEntry, int, error) {
	if err := EnsureLedgerCategories(userID); err != nil {
		return nil, apierr.CodeLedgerCreateFailed, err
	}
	if kind != "income" && kind != "expense" {
		return nil, apierr.CodeLedgerInvalid, errors.New("invalid kind")
	}
	if amount <= 0 {
		return nil, apierr.CodeLedgerInvalid, errors.New("amount required")
	}
	cat, err := dao.GetLedgerCategory(userID, categoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeLedgerCategoryNotFound, err
		}
		return nil, apierr.CodeLedgerCreateFailed, err
	}
	if cat.Kind != kind {
		return nil, apierr.CodeLedgerInvalid, errors.New("category kind mismatch")
	}
	day, err := parseDay(occurredOn)
	if err != nil {
		return nil, apierr.CodeLedgerInvalid, err
	}
	e := &model.LedgerEntry{
		UserID:     userID,
		Kind:       kind,
		Amount:     amount,
		CategoryID: categoryID,
		OccurredOn: day,
		Note:       note,
	}
	if err := dao.CreateLedgerEntry(e); err != nil {
		return nil, apierr.CodeLedgerCreateFailed, err
	}
	out, err := dao.GetLedgerEntry(userID, e.ID)
	if err != nil {
		return e, 0, nil
	}
	return out, 0, nil
}

func UpdateLedgerEntry(userID, id int64, kind *string, amount, categoryID *int64, occurredOn, note *string) (*model.LedgerEntry, int, error) {
	e, err := dao.GetLedgerEntry(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeLedgerNotFound, err
		}
		return nil, apierr.CodeLedgerUpdateFailed, err
	}
	if kind != nil {
		if *kind != "income" && *kind != "expense" {
			return nil, apierr.CodeLedgerInvalid, errors.New("invalid kind")
		}
		e.Kind = *kind
	}
	if amount != nil {
		if *amount <= 0 {
			return nil, apierr.CodeLedgerInvalid, errors.New("invalid amount")
		}
		e.Amount = *amount
	}
	if categoryID != nil {
		cat, err := dao.GetLedgerCategory(userID, *categoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apierr.CodeLedgerCategoryNotFound, err
			}
			return nil, apierr.CodeLedgerUpdateFailed, err
		}
		if cat.Kind != e.Kind {
			return nil, apierr.CodeLedgerInvalid, errors.New("category kind mismatch")
		}
		e.CategoryID = *categoryID
	}
	if occurredOn != nil {
		day, err := parseDay(*occurredOn)
		if err != nil {
			return nil, apierr.CodeLedgerInvalid, err
		}
		e.OccurredOn = day
	}
	if note != nil {
		e.Note = *note
	}
	if err := dao.UpdateLedgerEntry(userID, e); err != nil {
		return nil, apierr.CodeLedgerUpdateFailed, err
	}
	out, err := dao.GetLedgerEntry(userID, id)
	if err != nil {
		return e, 0, nil
	}
	return out, 0, nil
}

func DeleteLedgerEntry(userID, id int64) (int, error) {
	if _, err := dao.GetLedgerEntry(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeLedgerNotFound, err
		}
		return apierr.CodeLedgerDeleteFailed, err
	}
	if err := dao.SoftDeleteLedgerEntry(userID, id); err != nil {
		return apierr.CodeLedgerDeleteFailed, err
	}
	return 0, nil
}

func LedgerSummary(userID int64, month string) (*LedgerSummaryResult, int, error) {
	if _, err := time.ParseInLocation("2006-01", month, time.Local); err != nil {
		return nil, apierr.CodeLedgerInvalid, err
	}
	kinds, err := dao.SumLedgerByKind(userID, month)
	if err != nil {
		return nil, apierr.CodeLedgerListFailed, err
	}
	var income, expense int64
	for _, k := range kinds {
		switch k.Kind {
		case "income":
			income = k.Total
		case "expense":
			expense = k.Total
		}
	}
	cats, err := dao.SumLedgerByCategory(userID, month)
	if err != nil {
		return nil, apierr.CodeLedgerListFailed, err
	}
	briefs := make([]LedgerCatBrief, 0, len(cats))
	for _, c := range cats {
		briefs = append(briefs, LedgerCatBrief{
			CategoryID: c.CategoryID,
			Kind:       c.Kind,
			Name:       c.Name,
			Total:      c.Total,
		})
	}
	return &LedgerSummaryResult{
		Month:      month,
		Income:     income,
		Expense:    expense,
		Balance:    income - expense,
		ByCategory: briefs,
	}, 0, nil
}

func LedgerMonthBriefFor(userID int64, now time.Time) (*LedgerMonthBrief, error) {
	month := now.Format("2006-01")
	sum, code, err := LedgerSummary(userID, month)
	if err != nil {
		_ = code
		return nil, err
	}
	return &LedgerMonthBrief{Month: month, Income: sum.Income, Expense: sum.Expense}, nil
}
