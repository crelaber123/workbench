package request

type FavoriteListReq struct {
	CursorReq
	Source string `form:"source"`
	Q      string `form:"q"`
}

type FavoriteCaptureReq struct {
	Raw string `json:"raw"`
}

type FavoriteCreateReq struct {
	Source    string `json:"source"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	Note      string `json:"note"`
	IsStarred int8   `json:"isStarred"`
}

type FavoriteUpdateReq struct {
	Title     *string `json:"title"`
	Note      *string `json:"note"`
	URL       *string `json:"url"`
	Source    *string `json:"source"`
	IsStarred *int8   `json:"isStarred"`
}
