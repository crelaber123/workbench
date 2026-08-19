package service

import "workbench/server/model"

// MaxMemoFolderDepth is the max nesting levels from root (root children = 1).
const MaxMemoFolderDepth = 3

type folderLink struct {
	ID       int64
	ParentID int64
}

func folderLinksFromModels(rows []model.MemoFolder) []folderLink {
	out := make([]folderLink, len(rows))
	for i, r := range rows {
		out[i] = folderLink{ID: r.ID, ParentID: r.ParentID}
	}
	return out
}

func folderDepthOf(rows []folderLink, id int64) int {
	if id <= 0 {
		return 0
	}
	parent := make(map[int64]int64, len(rows))
	for _, r := range rows {
		parent[r.ID] = r.ParentID
	}
	if _, ok := parent[id]; !ok {
		return 0
	}
	depth := 0
	cur := id
	for i := 0; i < 64 && cur > 0; i++ {
		depth++
		p, ok := parent[cur]
		if !ok {
			break
		}
		cur = p
	}
	return depth
}

func folderSubtreeHeight(rows []folderLink, rootID int64) int {
	children := make(map[int64][]int64, len(rows))
	for _, r := range rows {
		children[r.ParentID] = append(children[r.ParentID], r.ID)
	}
	var height func(id int64) int
	height = func(id int64) int {
		maxChild := 0
		for _, cid := range children[id] {
			h := height(cid)
			if h > maxChild {
				maxChild = h
			}
		}
		return maxChild + 1
	}
	return height(rootID)
}

func folderCreateDepth(rows []folderLink, parentID int64) int {
	if parentID <= 0 {
		return 1
	}
	return folderDepthOf(rows, parentID) + 1
}

func folderMoveExceedsMax(rows []folderLink, id, newParentID int64, maxDepth int) bool {
	newDepth := folderCreateDepth(rows, newParentID)
	h := folderSubtreeHeight(rows, id)
	return newDepth+h-1 > maxDepth
}
