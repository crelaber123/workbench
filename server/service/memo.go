package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/internal/paging"
	"workbench/server/model"
	apierr "workbench/server/util/errors"
)

type ListResult[T any] struct {
	List    []T  `json:"list"`
	HasMore bool `json:"hasMore"`
}

func ListMemos(cursor int64) (*ListResult[model.Memo], int, error) {
	rows, err := dao.ListMemos(cursor)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	return &ListResult[model.Memo]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func SearchMemos(q string, cursor int64) (*ListResult[model.Memo], int, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, apierr.CodeBadRequest, errors.New("q required")
	}
	rows, err := dao.SearchMemos(q, cursor)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	return &ListResult[model.Memo]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func GetMemo(id int64) (*model.Memo, int, error) {
	m, err := dao.GetMemo(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeMemoNotFound, err
		}
		return nil, apierr.CodeMemoListFailed, err
	}
	return m, 0, nil
}

func CreateMemo(title, body string, isTodo, isDone, isPinned int8, tagNames []string) (*model.Memo, int, error) {
	m := &model.Memo{
		Title:    title,
		Body:     body,
		IsTodo:   isTodo,
		IsDone:   isDone,
		IsPinned: isPinned,
	}
	if err := dao.CreateMemo(m); err != nil {
		return nil, apierr.CodeMemoCreateFailed, err
	}
	if len(tagNames) > 0 {
		if err := dao.ReplaceMemoTags(m.ID, tagNames); err != nil {
			return nil, apierr.CodeMemoCreateFailed, err
		}
	}
	return GetMemo(m.ID)
}

func UpdateMemo(id int64, title, body *string, isTodo, isDone, isPinned *int8, tagNames []string, tagsSet bool) (*model.Memo, int, error) {
	m, code, err := GetMemo(id)
	if err != nil {
		return nil, code, err
	}
	if title != nil {
		m.Title = *title
	}
	if body != nil {
		m.Body = *body
	}
	if isTodo != nil {
		m.IsTodo = *isTodo
	}
	if isDone != nil {
		m.IsDone = *isDone
	}
	if isPinned != nil {
		m.IsPinned = *isPinned
	}
	if err := dao.UpdateMemoFields(m); err != nil {
		return nil, apierr.CodeMemoUpdateFailed, err
	}
	if tagsSet {
		if err := dao.ReplaceMemoTags(id, tagNames); err != nil {
			return nil, apierr.CodeMemoUpdateFailed, err
		}
	}
	return GetMemo(id)
}

func DeleteMemo(id int64) (int, error) {
	if _, code, err := GetMemo(id); err != nil {
		return code, err
	}
	if err := dao.SoftDeleteMemo(id); err != nil {
		return apierr.CodeMemoDeleteFailed, err
	}
	return 0, nil
}
