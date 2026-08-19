package dao

import (
	"time"

	"gorm.io/gorm"

	"workbench/server/internal/database"
	"workbench/server/internal/paging"
	"workbench/server/model"
)

func ListMemos(userID, cursor int64, folderID *int64) ([]model.Memo, error) {
	var rows []model.Memo
	db := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0 AND user_id = ?", userID)
	if folderID != nil {
		db = db.Where("folder_id = ?", *folderID)
	}
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("is_pinned DESC, id DESC").Limit(paging.ListLimit).
		Preload("Tags", "deleted_at = 0").Find(&rows).Error
	return rows, err
}

func SearchMemos(userID int64, q string, cursor int64) ([]model.Memo, error) {
	var rows []model.Memo
	like := "%" + q + "%"
	db := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Where("title LIKE ? OR body LIKE ?", like, like)
	if cursor > 0 {
		db = db.Where("id < ?", cursor)
	}
	err := db.Order("id DESC").Limit(paging.ListLimit).
		Preload("Tags", "deleted_at = 0").Find(&rows).Error
	return rows, err
}

func GetMemo(userID, id int64) (*model.Memo, error) {
	var m model.Memo
	err := database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Preload("Tags", "deleted_at = 0").
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func CreateMemo(m *model.Memo) error {
	return database.DB().Create(m).Error
}

func UpdateMemoFields(userID int64, m *model.Memo) error {
	return database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", m.ID, userID).
		Updates(map[string]any{
			"title":     m.Title,
			"body":      m.Body,
			"is_todo":   m.IsTodo,
			"is_done":   m.IsDone,
			"is_pinned": m.IsPinned,
			"folder_id": m.FolderID,
		}).Error
}

func SoftDeleteMemo(userID, id int64) error {
	return database.DB().Unscoped().Model(&model.Memo{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Update("deleted_at", time.Now().Unix()).Error
}

func ReplaceMemoTags(userID, memoID int64, tagNames []string) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("memo_id = ?", memoID).Delete(&model.MemoTag{}).Error; err != nil {
			return err
		}
		for _, name := range tagNames {
			name = trimTag(name)
			if name == "" {
				continue
			}
			var tag model.Tag
			err := tx.Unscoped().Where("user_id = ? AND name = ? AND deleted_at = 0", userID, name).
				FirstOrCreate(&tag, model.Tag{UserID: userID, Name: name}).Error
			if err != nil {
				return err
			}
			if err := tx.Create(&model.MemoTag{MemoID: memoID, TagID: tag.ID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ListOpenTodos(userID int64, limit int) ([]model.Memo, error) {
	var rows []model.Memo
	err := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0 AND user_id = ? AND is_todo = 1 AND is_done = 0", userID).
		Order("is_pinned DESC, id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func ListRecentMemos(userID int64, limit int) ([]model.Memo, error) {
	var rows []model.Memo
	err := database.DB().Unscoped().Model(&model.Memo{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Order("updated_at DESC, id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func ListMemoFolders(userID int64) ([]model.MemoFolder, error) {
	var rows []model.MemoFolder
	err := database.DB().Unscoped().Model(&model.MemoFolder{}).
		Where("deleted_at = 0 AND user_id = ?", userID).
		Order("sort DESC, id ASC").Find(&rows).Error
	return rows, err
}

func GetMemoFolder(userID, id int64) (*model.MemoFolder, error) {
	var f model.MemoFolder
	err := database.DB().Unscoped().Model(&model.MemoFolder{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func CreateMemoFolder(f *model.MemoFolder) error {
	return database.DB().Create(f).Error
}

func UpdateMemoFolder(userID int64, f *model.MemoFolder) error {
	return database.DB().Unscoped().Model(&model.MemoFolder{}).
		Where("id = ? AND user_id = ? AND deleted_at = 0", f.ID, userID).
		Updates(map[string]any{
			"name":      f.Name,
			"parent_id": f.ParentID,
			"sort":      f.Sort,
		}).Error
}

func SoftDeleteMemoFolderTree(userID, rootID int64) error {
	return database.DB().Transaction(func(tx *gorm.DB) error {
		ids, err := collectFolderDescendants(tx, userID, rootID)
		if err != nil {
			return err
		}
		now := time.Now().Unix()
		return tx.Unscoped().Model(&model.MemoFolder{}).
			Where("user_id = ? AND deleted_at = 0 AND id IN ?", userID, ids).
			Update("deleted_at", now).Error
	})
}

func CountMemosInFolderTree(userID, rootID int64) (int64, error) {
	var all []model.MemoFolder
	err := database.DB().Unscoped().Model(&model.MemoFolder{}).
		Where("user_id = ? AND deleted_at = 0", userID).
		Select("id", "parent_id").Find(&all).Error
	if err != nil {
		return 0, err
	}
	children := map[int64][]int64{}
	for _, f := range all {
		children[f.ParentID] = append(children[f.ParentID], f.ID)
	}
	ids := []int64{rootID}
	queue := []int64{rootID}
	seen := map[int64]struct{}{rootID: {}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, cid := range children[cur] {
			if _, ok := seen[cid]; ok {
				continue
			}
			seen[cid] = struct{}{}
			ids = append(ids, cid)
			queue = append(queue, cid)
		}
	}
	var n int64
	err = database.DB().Unscoped().Model(&model.Memo{}).
		Where("user_id = ? AND deleted_at = 0 AND folder_id IN ?", userID, ids).
		Count(&n).Error
	return n, err
}

func collectFolderDescendants(tx *gorm.DB, userID, rootID int64) ([]int64, error) {
	var all []model.MemoFolder
	if err := tx.Unscoped().Model(&model.MemoFolder{}).
		Where("user_id = ? AND deleted_at = 0", userID).
		Select("id", "parent_id").Find(&all).Error; err != nil {
		return nil, err
	}
	children := map[int64][]int64{}
	for _, f := range all {
		children[f.ParentID] = append(children[f.ParentID], f.ID)
	}
	out := []int64{rootID}
	queue := []int64{rootID}
	seen := map[int64]struct{}{rootID: {}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, cid := range children[cur] {
			if _, ok := seen[cid]; ok {
				continue
			}
			seen[cid] = struct{}{}
			out = append(out, cid)
			queue = append(queue, cid)
		}
	}
	return out, nil
}

func FolderIsDescendant(userID, ancestorID, maybeChildID int64) (bool, error) {
	if maybeChildID == 0 {
		return false, nil
	}
	var all []model.MemoFolder
	err := database.DB().Unscoped().Model(&model.MemoFolder{}).
		Where("user_id = ? AND deleted_at = 0", userID).
		Select("id", "parent_id").Find(&all).Error
	if err != nil {
		return false, err
	}
	parent := map[int64]int64{}
	for _, f := range all {
		parent[f.ID] = f.ParentID
	}
	cur := maybeChildID
	for i := 0; i < 64 && cur > 0; i++ {
		if cur == ancestorID {
			return true, nil
		}
		p, ok := parent[cur]
		if !ok {
			break
		}
		cur = p
	}
	return false, nil
}

func trimTag(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
