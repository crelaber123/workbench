package service

import (
	"time"

	"workbench/server/dao"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type Dashboard struct {
	Todos           []model.Memo     `json:"todos"`
	RecentFavorites []model.Favorite `json:"recentFavorites"`
	FrequentTools   []FrequentTool   `json:"frequentTools"`
}

type FrequentTool struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

func GetDashboard() (*Dashboard, int, error) {
	todos, err := dao.ListOpenTodos(10)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	if todos == nil {
		todos = []model.Memo{}
	}
	favs, err := dao.ListRecentFavorites(10)
	if err != nil {
		return nil, apierr.CodeFavoriteListFailed, err
	}
	if favs == nil {
		favs = []model.Favorite{}
	}
	since := time.Now().AddDate(0, 0, -7)
	counts, err := dao.FrequentTools(since, 4)
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	tools := make([]FrequentTool, 0, len(counts))
	for _, c := range counts {
		tools = append(tools, FrequentTool{Tool: c.Tool, Count: c.Count})
	}
	return &Dashboard{
		Todos:           todos,
		RecentFavorites: favs,
		FrequentTools:   tools,
	}, 0, nil
}
