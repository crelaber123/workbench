package service

import (
	"errors"
	"net/url"
	"strings"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/internal/config"
	"workbench/server/internal/paging"
	"workbench/server/model"
	"workbench/server/util/capture"
	apierr "workbench/server/util/errors"
)

func ListFavorites(userID, cursor int64, source string, categoryID, tagID int64, q string) (*ListResult[model.Favorite], int, error) {
	rows, err := dao.ListFavorites(userID, cursor, source, categoryID, tagID, strings.TrimSpace(q))
	if err != nil {
		return nil, apierr.CodeFavoriteListFailed, err
	}
	return &ListResult[model.Favorite]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func GetFavorite(userID, id int64) (*model.Favorite, int, error) {
	f, err := dao.GetFavorite(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeFavoriteNotFound, err
		}
		return nil, apierr.CodeFavoriteListFailed, err
	}
	return f, 0, nil
}

func CaptureFavorite(userID int64, raw string) (*model.Favorite, int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, apierr.CodeBadRequest, errors.New("empty raw")
	}
	f, err := buildFavoriteFromRaw(raw)
	if err != nil {
		return nil, apierr.CodeFavoriteCaptureFailed, err
	}
	if err := dao.CreateFavorite(userID, f); err != nil {
		return nil, apierr.CodeFavoriteCaptureFailed, err
	}
	return GetFavorite(userID, f.ID)
}

func RefreshFavorite(userID, id int64) (*model.Favorite, int, error) {
	f, code, err := GetFavorite(userID, id)
	if err != nil {
		return nil, code, err
	}
	raw := f.URL
	if f.RawText != nil && strings.TrimSpace(*f.RawText) != "" {
		raw = *f.RawText
	}
	built, err := buildFavoriteFromRaw(raw)
	if err != nil {
		return nil, apierr.CodeFavoriteCaptureFailed, err
	}
	f.Source = built.Source
	f.URL = built.URL
	f.Title = built.Title
	f.Summary = built.Summary
	f.CoverURL = built.CoverURL
	if err := dao.UpdateFavorite(userID, f); err != nil {
		return nil, apierr.CodeFavoriteUpdateFailed, err
	}
	return GetFavorite(userID, id)
}

func buildFavoriteFromRaw(raw string) (*model.Favorite, error) {
	urls := capture.ExtractURLs(raw)
	link := ""
	if len(urls) > 0 {
		link = urls[0]
	}
	shareTitle, shareSummary := capture.ParseShareText(raw)
	source := capture.DetectSource(link, raw)

	timeout := 12
	ua := capture.DefaultUA
	if cfg := config.Get(); cfg != nil {
		if cfg.Capture.TimeoutSec > 0 {
			timeout = cfg.Capture.TimeoutSec
		}
		if cfg.Capture.UserAgent != "" {
			ua = cfg.Capture.UserAgent
		}
	}

	title := shareTitle
	summary := shareSummary
	cover := ""
	finalURL := link

	if link != "" {
		meta := capture.EnrichMeta(link, timeout, ua)
		if meta.FinalURL != "" {
			finalURL = meta.FinalURL
			source = capture.DetectSource(finalURL, raw)
		}
		if meta.Title != "" && !isWeakTitle(meta.Title, finalURL) {
			title = meta.Title
		} else if title == "" && meta.Title != "" {
			title = meta.Title
		}
		if meta.Summary != "" {
			summary = meta.Summary
		}
		cover = meta.CoverURL
	}

	if title == "" {
		title = shareTitle
	}
	if summary == "" {
		summary = shareSummary
	}
	if title == "" && finalURL != "" {
		title = finalURL
	}
	if title == "" {
		title = "未命名"
	}

	var rawPtr *string
	if raw != "" {
		rawPtr = &raw
	}
	return &model.Favorite{
		Source:   source,
		URL:      finalURL,
		Title:    title,
		Summary:  summary,
		CoverURL: cover,
		RawText:  rawPtr,
	}, nil
}

func isWeakTitle(title, link string) bool {
	trimmed := strings.TrimSpace(title)
	t := strings.ToLower(trimmed)
	if t == "" || t == "微信公众平台" || t == "douyin" || t == "抖音" ||
		t == "小红书" || t == "xiaohongshu" || t == "xhs" || t == "red" {
		return true
	}
	if strings.HasPrefix(trimmed, "小红书") || strings.Contains(trimmed, "你的生活兴趣社区") {
		return true
	}
	u, err := url.Parse(link)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return t == host || t == strings.ToLower(u.Host)
}

func CreateFavoriteManual(userID int64, source, link, title, summary, note string, isStarred int8, categoryID int64, tagIDs []int64) (*model.Favorite, int, error) {
	if source == "" {
		source = capture.DetectSource(link, link)
	}
	if categoryID > 0 {
		if _, err := dao.GetFavCategory(userID, categoryID); err != nil {
			return nil, apierr.CodeFavCategoryNotFound, err
		}
	}
	f := &model.Favorite{
		UserID:     userID,
		Source:     source,
		URL:        link,
		Title:      title,
		Summary:    summary,
		Note:       note,
		IsStarred:  isStarred,
		CategoryID: categoryID,
	}
	if err := dao.CreateFavorite(userID, f); err != nil {
		return nil, apierr.CodeFavoriteCreateFailed, err
	}
	if len(tagIDs) > 0 {
		if err := dao.ReplaceFavoriteTags(userID, f.ID, tagIDs); err != nil {
			return nil, apierr.CodeFavoriteUpdateFailed, err
		}
	}
	return GetFavorite(userID, f.ID)
}

func UpdateFavorite(userID, id int64, title, summary, note, link, source *string, isStarred *int8, categoryID *int64, tagIDs []int64, setTags bool) (*model.Favorite, int, error) {
	f, code, err := GetFavorite(userID, id)
	if err != nil {
		return nil, code, err
	}
	if title != nil {
		f.Title = *title
	}
	if summary != nil {
		f.Summary = *summary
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
	if categoryID != nil {
		if *categoryID > 0 {
			if _, err := dao.GetFavCategory(userID, *categoryID); err != nil {
				return nil, apierr.CodeFavCategoryNotFound, err
			}
		}
		f.CategoryID = *categoryID
	}
	if err := dao.UpdateFavorite(userID, f); err != nil {
		return nil, apierr.CodeFavoriteUpdateFailed, err
	}
	if setTags {
		if err := dao.ReplaceFavoriteTags(userID, id, tagIDs); err != nil {
			return nil, apierr.CodeFavoriteUpdateFailed, err
		}
	}
	return GetFavorite(userID, id)
}

func DeleteFavorite(userID, id int64) (int, error) {
	if _, code, err := GetFavorite(userID, id); err != nil {
		return code, err
	}
	if err := dao.SoftDeleteFavorite(userID, id); err != nil {
		return apierr.CodeFavoriteUpdateFailed, err
	}
	return 0, nil
}

type FavoritePreview struct {
	ID       int64  `json:"id"`
	Source   string `json:"source"`
	URL      string `json:"url"`
	FinalURL string `json:"finalUrl"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
	HTML     string `json:"html"`
	Text     string `json:"text"`
}

func PreviewFavorite(userID, id int64) (*FavoritePreview, int, error) {
	f, code, err := GetFavorite(userID, id)
	if err != nil {
		return nil, code, err
	}
	timeout := 15
	if cfg := config.Get(); cfg != nil && cfg.Capture.TimeoutSec > 0 {
		timeout = cfg.Capture.TimeoutSec
	}
	art := capture.FetchArticle(f.URL, timeout)
	title := art.Title
	if title == "" {
		title = f.Title
	}
	cover := art.CoverURL
	if cover == "" {
		cover = f.CoverURL
	}
	htmlBody := art.HTML
	if strings.TrimSpace(htmlBody) == "" {
		parts := make([]string, 0, 3)
		if f.Summary != "" {
			parts = append(parts, "<p>"+htmlEscapeText(f.Summary)+"</p>")
		}
		if f.Note != "" {
			parts = append(parts, "<p>"+htmlEscapeText(f.Note)+"</p>")
		}
		if len(parts) == 0 {
			parts = append(parts, "<p>未能提取正文。可使用「浏览器打开」查看原文。</p>")
		}
		htmlBody = strings.Join(parts, "")
	}
	return &FavoritePreview{
		ID:       f.ID,
		Source:   f.Source,
		URL:      f.URL,
		FinalURL: art.FinalURL,
		Title:    title,
		CoverURL: cover,
		HTML:     htmlBody,
		Text:     art.Text,
	}, 0, nil
}

func htmlEscapeText(s string) string {
	replacer := strings.NewReplacer(
		`&`, "&amp;",
		`<`, "&lt;",
		`>`, "&gt;",
		`"`, "&quot;",
	)
	return replacer.Replace(s)
}

// --- categories ---

func ListFavCategories(userID int64) ([]model.FavCategory, int, error) {
	rows, err := dao.ListFavCategories(userID)
	if err != nil {
		return nil, apierr.CodeFavCategoryListFailed, err
	}
	return rows, 0, nil
}

func CreateFavCategory(userID int64, name string, sort int) (*model.FavCategory, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.CodeBadRequest, errors.New("empty name")
	}
	c := &model.FavCategory{UserID: userID, Name: name, Sort: sort}
	if err := dao.CreateFavCategory(userID, c); err != nil {
		return nil, apierr.CodeFavCategoryCreateFailed, err
	}
	return c, 0, nil
}

func UpdateFavCategory(userID, id int64, name *string, sort *int) (*model.FavCategory, int, error) {
	c, err := dao.GetFavCategory(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeFavCategoryNotFound, err
		}
		return nil, apierr.CodeFavCategoryListFailed, err
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, apierr.CodeBadRequest, errors.New("empty name")
		}
		c.Name = n
	}
	if sort != nil {
		c.Sort = *sort
	}
	if err := dao.UpdateFavCategory(userID, c); err != nil {
		return nil, apierr.CodeFavCategoryUpdateFailed, err
	}
	out, err := dao.GetFavCategory(userID, id)
	if err != nil {
		return nil, apierr.CodeFavCategoryListFailed, err
	}
	return out, 0, nil
}

func DeleteFavCategory(userID, id int64) (int, error) {
	if _, err := dao.GetFavCategory(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeFavCategoryNotFound, err
		}
		return apierr.CodeFavCategoryListFailed, err
	}
	if err := dao.SoftDeleteFavCategory(userID, id); err != nil {
		return apierr.CodeFavCategoryUpdateFailed, err
	}
	return 0, nil
}

// --- tags ---

func ListFavTags(userID int64) ([]model.FavTag, int, error) {
	rows, err := dao.ListFavTags(userID)
	if err != nil {
		return nil, apierr.CodeFavTagListFailed, err
	}
	return rows, 0, nil
}

func CreateFavTag(userID int64, name string) (*model.FavTag, int, error) {
	t, err := dao.FindOrCreateFavTagByName(userID, name)
	if err != nil {
		return nil, apierr.CodeFavTagCreateFailed, err
	}
	return t, 0, nil
}

func UpdateFavTag(userID, id int64, name string) (*model.FavTag, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.CodeBadRequest, errors.New("empty name")
	}
	t, err := dao.GetFavTag(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeFavTagNotFound, err
		}
		return nil, apierr.CodeFavTagListFailed, err
	}
	t.Name = name
	if err := dao.UpdateFavTag(userID, t); err != nil {
		return nil, apierr.CodeFavTagUpdateFailed, err
	}
	out, err := dao.GetFavTag(userID, id)
	if err != nil {
		return nil, apierr.CodeFavTagListFailed, err
	}
	return out, 0, nil
}

func DeleteFavTag(userID, id int64) (int, error) {
	if _, err := dao.GetFavTag(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeFavTagNotFound, err
		}
		return apierr.CodeFavTagListFailed, err
	}
	if err := dao.SoftDeleteFavTag(userID, id); err != nil {
		return apierr.CodeFavTagUpdateFailed, err
	}
	return 0, nil
}
