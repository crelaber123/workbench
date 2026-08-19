package service

import (
	"time"

	"workbench/server/dao"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type Dashboard struct {
	Todos             []model.Memo          `json:"todos"`
	RecentMemos       []model.Memo          `json:"recentMemos"`
	RecentFavorites   []model.Favorite      `json:"recentFavorites"`
	FrequentTools     []FrequentTool        `json:"frequentTools"`
	HabitsToday       []HabitTodayItem      `json:"habitsToday"`
	AnniversariesSoon []AnniversarySoonItem `json:"anniversariesSoon"`
	LedgerMonthBrief  *LedgerMonthBrief     `json:"ledgerMonthBrief,omitempty"`
}

type FrequentTool struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

func GetDashboard(userID int64) (*Dashboard, int, error) {
	todos, err := dao.ListOpenTodos(userID, 10)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	if todos == nil {
		todos = []model.Memo{}
	}
	recentMemos, err := dao.ListRecentMemos(userID, 10)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	if recentMemos == nil {
		recentMemos = []model.Memo{}
	}
	favs, err := dao.ListRecentFavorites(userID, 10)
	if err != nil {
		return nil, apierr.CodeFavoriteListFailed, err
	}
	if favs == nil {
		favs = []model.Favorite{}
	}
	since := time.Now().AddDate(0, 0, -7)
	counts, err := dao.FrequentTools(userID, since, 4)
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	tools := make([]FrequentTool, 0, len(counts))
	for _, c := range counts {
		tools = append(tools, FrequentTool{Tool: c.Tool, Count: c.Count})
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	habits, err := HabitsToday(userID, today)
	if err != nil || habits == nil {
		habits = []HabitTodayItem{}
	}
	soon, _, err := ListAnniversariesSoon(userID, 30)
	if err != nil || soon == nil {
		soon = []AnniversarySoonItem{}
	}
	brief, err := LedgerMonthBriefFor(userID, now)
	if err != nil {
		brief = nil
	}

	return &Dashboard{
		Todos:             todos,
		RecentMemos:       recentMemos,
		RecentFavorites:   favs,
		FrequentTools:     tools,
		HabitsToday:       habits,
		AnniversariesSoon: soon,
		LedgerMonthBrief:  brief,
	}, 0, nil
}
