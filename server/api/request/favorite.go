package request

type FavoriteListReq struct {
	CursorReq
	Source     string `form:"source" binding:"omitempty,oneof=douyin wechat xhs web unknown"`
	CategoryID int64  `form:"categoryId" binding:"gte=0"`
	TagID      int64  `form:"tagId" binding:"gte=0"`
	Q          string `form:"q"`
}

type FavoriteCaptureReq struct {
	Raw string `json:"raw" binding:"required"`
}

type FavoriteCreateReq struct {
	Source     string  `json:"source" binding:"omitempty,oneof=douyin wechat xhs web unknown"`
	URL        string  `json:"url"`
	Title      string  `json:"title"`
	Summary    string  `json:"summary"`
	Note       string  `json:"note"`
	IsStarred  int8    `json:"isStarred" binding:"oneof=0 1"`
	CategoryID int64   `json:"categoryId" binding:"gte=0"`
	TagIDs     []int64 `json:"tagIds"`
}

type FavoriteUpdateReq struct {
	Title      *string `json:"title"`
	Summary    *string `json:"summary"`
	Note       *string `json:"note"`
	URL        *string `json:"url"`
	Source     *string `json:"source" binding:"omitempty,oneof=douyin wechat xhs web unknown"`
	IsStarred  *int8   `json:"isStarred" binding:"omitempty,oneof=0 1"`
	CategoryID *int64  `json:"categoryId" binding:"omitempty,gte=0"`
	TagIDs     []int64 `json:"tagIds"`
	SetTags    bool    `json:"setTags"`
}

type FavCategoryCreateReq struct {
	Name string `json:"name" binding:"required"`
	Sort int    `json:"sort"`
}

type FavCategoryUpdateReq struct {
	Name *string `json:"name" binding:"omitempty,min=1"`
	Sort *int    `json:"sort"`
}

type FavTagCreateReq struct {
	Name string `json:"name" binding:"required"`
}

type FavTagUpdateReq struct {
	Name string `json:"name" binding:"required"`
}

type MediaProxyReq struct {
	U string `form:"u" binding:"required"`
}
