package errors

const (
	CodeOK = 0

	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeInternal     = 500

	// Memo 10000-10099
	CodeMemoNotFound     = 10001
	CodeMemoCreateFailed = 10002
	CodeMemoUpdateFailed = 10003
	CodeMemoListFailed   = 10004
	CodeMemoDeleteFailed = 10005

	// Favorite 11000-11099
	CodeFavoriteNotFound     = 11001
	CodeFavoriteCreateFailed = 11002
	CodeFavoriteUpdateFailed = 11003
	CodeFavoriteListFailed   = 11004
	CodeFavoriteCaptureFailed = 11005

	// Tool 12000-12099
	CodeToolJSONInvalid      = 12001
	CodeToolBase64Invalid    = 12002
	CodeToolTimestampInvalid = 12003
	CodeToolFailed           = 12004

	// Settings 13000-13099
	CodeSettingsDBFailed = 13001
)

var messages = map[int]string{
	CodeOK:                   "ok",
	CodeBadRequest:           "参数错误",
	CodeUnauthorized:         "未授权",
	CodeForbidden:            "无权限",
	CodeNotFound:             "资源不存在",
	CodeInternal:             "内部错误",
	CodeMemoNotFound:         "备忘不存在",
	CodeMemoCreateFailed:     "创建备忘失败",
	CodeMemoUpdateFailed:     "更新备忘失败",
	CodeMemoListFailed:       "备忘列表失败",
	CodeMemoDeleteFailed:     "删除备忘失败",
	CodeFavoriteNotFound:     "收藏不存在",
	CodeFavoriteCreateFailed: "创建收藏失败",
	CodeFavoriteUpdateFailed: "更新收藏失败",
	CodeFavoriteListFailed:   "收藏列表失败",
	CodeFavoriteCaptureFailed: "收藏入库失败",
	CodeToolJSONInvalid:      "JSON 无效",
	CodeToolBase64Invalid:    "Base64 无效",
	CodeToolTimestampInvalid: "时间戳无效",
	CodeToolFailed:           "工具执行失败",
	CodeSettingsDBFailed:     "数据库连接失败",
}

func Message(code int) string {
	if m, ok := messages[code]; ok {
		return m
	}
	return "未知错误"
}
