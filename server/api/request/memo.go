package request

type CursorReq struct {
	Cursor int64 `form:"cursor"`
}

type IDUriReq struct {
	ID int64 `uri:"id" binding:"required,gt=0"`
}

func (r IDUriReq) Valid() bool { return r.ID > 0 }

type MemoListReq struct {
	CursorReq
	FolderID *int64 `form:"folderId"`
}

type MemoSearchReq struct {
	CursorReq
	Q string `form:"q" binding:"required"`
}

type MemoCreateReq struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	IsTodo   int8     `json:"isTodo" binding:"oneof=0 1"`
	IsDone   int8     `json:"isDone" binding:"oneof=0 1"`
	IsPinned int8     `json:"isPinned" binding:"oneof=0 1"`
	FolderID *int64   `json:"folderId"`
	TagNames []string `json:"tagNames"`
}

type MemoUpdateReq struct {
	Title    *string  `json:"title"`
	Body     *string  `json:"body"`
	IsTodo   *int8    `json:"isTodo" binding:"omitempty,oneof=0 1"`
	IsDone   *int8    `json:"isDone" binding:"omitempty,oneof=0 1"`
	IsPinned *int8    `json:"isPinned" binding:"omitempty,oneof=0 1"`
	FolderID *int64   `json:"folderId"`
	TagNames []string `json:"tagNames"`
}

type MemoFolderCreateReq struct {
	Name     string `json:"name" binding:"required"`
	ParentID int64  `json:"parentId" binding:"gte=0"`
	Sort     int    `json:"sort"`
}

type MemoFolderUpdateReq struct {
	Name     *string `json:"name" binding:"omitempty,min=1"`
	ParentID *int64  `json:"parentId" binding:"omitempty,gte=0"`
	Sort     *int    `json:"sort"`
}
