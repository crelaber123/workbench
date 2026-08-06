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
}

type MemoSearchReq struct {
	CursorReq
	Q string `form:"q" binding:"required"`
}

type MemoCreateReq struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	IsTodo   int8     `json:"isTodo"`
	IsDone   int8     `json:"isDone"`
	IsPinned int8     `json:"isPinned"`
	TagNames []string `json:"tagNames"`
}

type MemoUpdateReq struct {
	Title    *string  `json:"title"`
	Body     *string  `json:"body"`
	IsTodo   *int8    `json:"isTodo"`
	IsDone   *int8    `json:"isDone"`
	IsPinned *int8    `json:"isPinned"`
	TagNames []string `json:"tagNames"`
}
