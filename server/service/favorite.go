package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/internal/config"
	"workbench/server/internal/paging"
	"workbench/server/model"
	"workbench/server/util/capture"
	apierr "workbench/server/util/errors"
)

func ListFavorites(cursor int64, source, q string) (*ListResult[model.Favorite], int, error) {
	rows, err := dao.ListFavorites(cursor, source, strings.TrimSpace(q))
	if err != nil {
		return nil, apierr.CodeFavoriteListFailed, err
	}
	return &ListResult[model.Favorite]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func GetFavorite(id int64) (*model.Favorite, int, error) {
	f, err := dao.GetFavorite(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeFavoriteNotFound, err
		}
		return nil, apierr.CodeFavoriteListFailed, err
	}
	return f, 0, nil
}

func CaptureFavorite(raw string) (*model.Favorite, int, error) {
	raw = strings.TrimSpace(raw)
	urls := capture.ExtractURLs(raw)
	link := ""
	if len(urls) > 0 {
		link = urls[0]
	}
	source := capture.DetectSource(link, raw)
	cfg := config.Get()
	timeout := 8
	ua := "Workbench/1.0"
	if cfg != nil {
		if cfg.Capture.TimeoutSec > 0 {
			timeout = cfg.Capture.TimeoutSec
		}
		if cfg.Capture.UserAgent != "" {
			ua = cfg.Capture.UserAgent
		}
	}
	meta := capture.EnrichMeta(link, timeout, ua)
	title := meta.Title
	if title == "" && raw != "" {
		title = raw
		if len(title) > 64 {
			title = title[:64]
		}
	}
	var rawPtr *string
	if raw != "" {
		rawPtr = &raw
	}
	f := &model.Favorite{
		Source:   source,
		URL:      link,
		Title:    title,
		CoverURL: meta.CoverURL,
		RawText:  rawPtr,
	}
	if err := dao.CreateFavorite(f); err != nil {
		return nil, apierr.CodeFavoriteCaptureFailed, err
	}
	return GetFavorite(f.ID)
}

func CreateFavoriteManual(source, link, title, note string, isStarred int8) (*model.Favorite, int, error) {
	if source == "" {
		source = capture.DetectSource(link, link)
	}
	f := &model.Favorite{
		Source:    source,
		URL:       link,
		Title:     title,
		Note:      note,
		IsStarred: isStarred,
	}
	if err := dao.CreateFavorite(f); err != nil {
		return nil, apierr.CodeFavoriteCreateFailed, err
	}
	return GetFavorite(f.ID)
}

func UpdateFavorite(id int64, title, note, link, source *string, isStarred *int8) (*model.Favorite, int, error) {
	f, code, err := GetFavorite(id)
	if err != nil {
		return nil, code, err
	}
	if title != nil {
		f.Title = *title
	}
	if note != nil {
		f.Note = *note
	}
	if link != nil {
		f.URL = *link
	}
	if source != nil {
		f.Source = *source
	}
	if isStarred != nil {
		f.IsStarred = *isStarred
	}
	if err := dao.UpdateFavorite(f); err != nil {
		return nil, apierr.CodeFavoriteUpdateFailed, err
	}
	return GetFavorite(id)
}

func DeleteFavorite(id int64) (int, error) {
	if _, code, err := GetFavorite(id); err != nil {
		return code, err
	}
	if err := dao.SoftDeleteFavorite(id); err != nil {
		return apierr.CodeFavoriteUpdateFailed, err
	}
	return 0, nil
}
