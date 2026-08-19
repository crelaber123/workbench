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

func ListMemos(userID, cursor int64, folderID *int64) (*ListResult[model.Memo], int, error) {
	rows, err := dao.ListMemos(userID, cursor, folderID)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	return &ListResult[model.Memo]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func SearchMemos(userID int64, q string, cursor int64) (*ListResult[model.Memo], int, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, apierr.CodeBadRequest, errors.New("q required")
	}
	rows, err := dao.SearchMemos(userID, q, cursor)
	if err != nil {
		return nil, apierr.CodeMemoListFailed, err
	}
	return &ListResult[model.Memo]{List: rows, HasMore: paging.HasMore(len(rows))}, 0, nil
}

func GetMemo(userID, id int64) (*model.Memo, int, error) {
	m, err := dao.GetMemo(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeMemoNotFound, err
		}
		return nil, apierr.CodeMemoListFailed, err
	}
	return m, 0, nil
}

func resolveMemoFolderID(userID int64, folderID int64) (int64, int, error) {
	if folderID <= 0 {
		return 0, 0, nil
	}
	if _, err := dao.GetMemoFolder(userID, folderID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, apierr.CodeMemoFolderNotFound, err
		}
		return 0, apierr.CodeMemoFolderListFailed, err
	}
	return folderID, 0, nil
}

func CreateMemo(userID int64, title, body string, isTodo, isDone, isPinned int8, folderID int64, tagNames []string) (*model.Memo, int, error) {
	fid, code, err := resolveMemoFolderID(userID, folderID)
	if err != nil {
		return nil, code, err
	}
	m := &model.Memo{
		UserID:   userID,
		FolderID: fid,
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
		if err := dao.ReplaceMemoTags(userID, m.ID, tagNames); err != nil {
			return nil, apierr.CodeMemoCreateFailed, err
		}
	}
	return GetMemo(userID, m.ID)
}

func UpdateMemo(userID, id int64, title, body *string, isTodo, isDone, isPinned *int8, folderID *int64, tagNames []string, tagsSet bool) (*model.Memo, int, error) {
	m, code, err := GetMemo(userID, id)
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
	if folderID != nil {
		fid, code, err := resolveMemoFolderID(userID, *folderID)
		if err != nil {
			return nil, code, err
		}
		m.FolderID = fid
	}
	if err := dao.UpdateMemoFields(userID, m); err != nil {
		return nil, apierr.CodeMemoUpdateFailed, err
	}
	if tagsSet {
		if err := dao.ReplaceMemoTags(userID, id, tagNames); err != nil {
			return nil, apierr.CodeMemoUpdateFailed, err
		}
	}
	return GetMemo(userID, id)
}

func DeleteMemo(userID, id int64) (int, error) {
	if _, code, err := GetMemo(userID, id); err != nil {
		return code, err
	}
	if err := dao.SoftDeleteMemo(userID, id); err != nil {
		return apierr.CodeMemoDeleteFailed, err
	}
	return 0, nil
}

func ListMemoFolders(userID int64) ([]model.MemoFolder, int, error) {
	rows, err := dao.ListMemoFolders(userID)
	if err != nil {
		return nil, apierr.CodeMemoFolderListFailed, err
	}
	return rows, 0, nil
}

func CreateMemoFolder(userID int64, name string, parentID int64, sort int) (*model.MemoFolder, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.CodeMemoFolderInvalid, errors.New("empty name")
	}
	all, err := dao.ListMemoFolders(userID)
	if err != nil {
		return nil, apierr.CodeMemoFolderListFailed, err
	}
	links := folderLinksFromModels(all)
	if parentID > 0 {
		if folderDepthOf(links, parentID) == 0 {
			return nil, apierr.CodeMemoFolderNotFound, gorm.ErrRecordNotFound
		}
		if folderCreateDepth(links, parentID) > MaxMemoFolderDepth {
			return nil, apierr.CodeMemoFolderTooDeep, errors.New("folder too deep")
		}
	}
	f := &model.MemoFolder{UserID: userID, ParentID: parentID, Name: name, Sort: sort}
	if err := dao.CreateMemoFolder(f); err != nil {
		return nil, apierr.CodeMemoFolderCreateFailed, err
	}
	out, err := dao.GetMemoFolder(userID, f.ID)
	if err != nil {
		return nil, apierr.CodeMemoFolderListFailed, err
	}
	return out, 0, nil
}

func UpdateMemoFolder(userID, id int64, name *string, parentID *int64, sort *int) (*model.MemoFolder, int, error) {
	f, err := dao.GetMemoFolder(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeMemoFolderNotFound, err
		}
		return nil, apierr.CodeMemoFolderListFailed, err
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return nil, apierr.CodeMemoFolderInvalid, errors.New("empty name")
		}
		f.Name = n
	}
	if parentID != nil {
		pid := *parentID
		if pid == id {
			return nil, apierr.CodeMemoFolderInvalid, errors.New("cannot parent to self")
		}
		all, err := dao.ListMemoFolders(userID)
		if err != nil {
			return nil, apierr.CodeMemoFolderListFailed, err
		}
		links := folderLinksFromModels(all)
		if pid > 0 {
			if folderDepthOf(links, pid) == 0 {
				return nil, apierr.CodeMemoFolderNotFound, gorm.ErrRecordNotFound
			}
			// cannot move under own descendant
			ok, err := dao.FolderIsDescendant(userID, id, pid)
			if err != nil {
				return nil, apierr.CodeMemoFolderListFailed, err
			}
			if ok {
				return nil, apierr.CodeMemoFolderInvalid, errors.New("cycle")
			}
		}
		if folderMoveExceedsMax(links, id, pid, MaxMemoFolderDepth) {
			return nil, apierr.CodeMemoFolderTooDeep, errors.New("folder too deep")
		}
		f.ParentID = pid
	}
	if sort != nil {
		f.Sort = *sort
	}
	if err := dao.UpdateMemoFolder(userID, f); err != nil {
		return nil, apierr.CodeMemoFolderUpdateFailed, err
	}
	out, err := dao.GetMemoFolder(userID, id)
	if err != nil {
		return nil, apierr.CodeMemoFolderListFailed, err
	}
	return out, 0, nil
}

func DeleteMemoFolder(userID, id int64) (int, error) {
	if _, err := dao.GetMemoFolder(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apierr.CodeMemoFolderNotFound, err
		}
		return apierr.CodeMemoFolderListFailed, err
	}
	n, err := dao.CountMemosInFolderTree(userID, id)
	if err != nil {
		return apierr.CodeMemoFolderListFailed, err
	}
	if n > 0 {
		return apierr.CodeMemoFolderNotEmpty, errors.New("folder not empty")
	}
	if err := dao.SoftDeleteMemoFolderTree(userID, id); err != nil {
		return apierr.CodeMemoFolderUpdateFailed, err
	}
	return 0, nil
}
