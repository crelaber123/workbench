package service

import (
	"workbench/server/dao"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type Dashboard struct {
	Todos            []model.Memo     `json:"todos"`
	RecentFavorites  []model.Favorite `json:"recentFavorites"`
	FrequentTools    []FrequentTool   `json:"frequentTools"`
}

type FrequentTool struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

// Favorite placeholder until Task 8 — defined here to avoid import cycle later; real model in model/favorite.go
// For now dashboard returns empty favorites if model not ready — create stub model.

func GetDashboard() (*Dashboard, int, error) {
	todos, err := dao.ListOpenTodos(10)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	if todos == nil {
		todos = []model.Memo{}
	}
	return &Dashboard{
		Todos:           todos,
		RecentFavorites: []model.Favorite{},
		FrequentTools:   []FrequentTool{},
	}, 0, nil
}
