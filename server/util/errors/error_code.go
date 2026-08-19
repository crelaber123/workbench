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

	CodeMemoFolderNotFound     = 10010
	CodeMemoFolderCreateFailed = 10011
	CodeMemoFolderUpdateFailed = 10012
	CodeMemoFolderListFailed   = 10013
	CodeMemoFolderInvalid      = 10014
	CodeMemoFolderNotEmpty     = 10015
	CodeMemoFolderTooDeep      = 10016

	// Favorite 11000-11099
	CodeFavoriteNotFound      = 11001
	CodeFavoriteCreateFailed  = 11002
	CodeFavoriteUpdateFailed  = 11003
	CodeFavoriteListFailed    = 11004
	CodeFavoriteCaptureFailed = 11005

	CodeFavCategoryNotFound     = 11010
	CodeFavCategoryCreateFailed = 11011
	CodeFavCategoryUpdateFailed = 11012
	CodeFavCategoryListFailed   = 11013
	CodeFavTagNotFound          = 11020
	CodeFavTagCreateFailed      = 11021
	CodeFavTagUpdateFailed      = 11022
	CodeFavTagListFailed        = 11023

	// Tool 12000-12099
	CodeToolJSONInvalid      = 12001
	CodeToolBase64Invalid    = 12002
	CodeToolTimestampInvalid = 12003
	CodeToolFailed           = 12004
	CodeToolTextInvalid      = 12005
	CodeToolRegexInvalid     = 12006
	CodeToolUnitInvalid      = 12007
	CodeToolColorInvalid     = 12008
	CodeToolPasswordInvalid  = 12009
	CodeToolHashInvalid      = 12010
	CodeToolQRInvalid        = 12011
	CodeToolLotteryInvalid   = 12012
	CodeToolFunInvalid       = 12013
	CodeToolDailyInvalid     = 12014

	// Settings 13000-13099
	CodeSettingsDBFailed = 13001

	// Auth / User 14000-14099
	CodeAuthFailed       = 14001
	CodeAuthDisabled     = 14002
	CodeUserNotFound     = 14003
	CodeUserExists       = 14004
	CodeUserCreateFailed = 14005
	CodeUserUpdateFailed = 14006
	CodeUserListFailed   = 14007

	// Habit 15000-15099
	CodeHabitNotFound     = 15001
	CodeHabitCreateFailed = 15002
	CodeHabitUpdateFailed = 15003
	CodeHabitListFailed   = 15004
	CodeHabitDeleteFailed = 15005
	CodeHabitCheckFailed  = 15006
	CodeHabitInvalid      = 15007

	// Ledger 16000-16099
	CodeLedgerNotFound         = 16001
	CodeLedgerCreateFailed     = 16002
	CodeLedgerUpdateFailed     = 16003
	CodeLedgerListFailed       = 16004
	CodeLedgerDeleteFailed     = 16005
	CodeLedgerInvalid          = 16006
	CodeLedgerCategoryNotFound = 16010
	CodeLedgerCategoryInUse    = 16011
	CodeLedgerCategoryFailed   = 16012

	// Anniversary 17000-17099
	CodeAnniversaryNotFound     = 17001
	CodeAnniversaryCreateFailed = 17002
	CodeAnniversaryUpdateFailed = 17003
	CodeAnniversaryListFailed   = 17004
	CodeAnniversaryDeleteFailed = 17005
	CodeAnniversaryInvalid      = 17006
)

var messages = map[int]string{
	CodeOK:                      "ok",
	CodeBadRequest:              "参数错误",
	CodeUnauthorized:            "未授权",
	CodeForbidden:               "无权限",
	CodeNotFound:                "资源不存在",
	CodeInternal:                "内部错误",
	CodeMemoNotFound:            "备忘不存在",
	CodeMemoCreateFailed:        "创建备忘失败",
	CodeMemoUpdateFailed:        "更新备忘失败",
	CodeMemoListFailed:          "备忘列表失败",
	CodeMemoDeleteFailed:        "删除备忘失败",
	CodeMemoFolderNotFound:      "文件夹不存在",
	CodeMemoFolderCreateFailed:  "创建文件夹失败",
	CodeMemoFolderUpdateFailed:  "更新文件夹失败",
	CodeMemoFolderListFailed:    "文件夹列表失败",
	CodeMemoFolderInvalid:       "文件夹参数无效",
	CodeMemoFolderNotEmpty:      "文件夹下仍有备忘，请先删除或移走后再删除文件夹",
	CodeMemoFolderTooDeep:       "文件夹最多支持三级",
	CodeFavoriteNotFound:        "抖音微信收藏不存在",
	CodeFavoriteCreateFailed:    "创建抖音微信收藏失败",
	CodeFavoriteUpdateFailed:    "更新抖音微信收藏失败",
	CodeFavoriteListFailed:      "抖音微信收藏列表失败",
	CodeFavoriteCaptureFailed:   "抖音微信收藏入库失败",
	CodeFavCategoryNotFound:     "分类不存在",
	CodeFavCategoryCreateFailed: "创建分类失败",
	CodeFavCategoryUpdateFailed: "更新分类失败",
	CodeFavCategoryListFailed:   "分类列表失败",
	CodeFavTagNotFound:          "标签不存在",
	CodeFavTagCreateFailed:      "创建标签失败",
	CodeFavTagUpdateFailed:      "更新标签失败",
	CodeFavTagListFailed:        "标签列表失败",
	CodeToolJSONInvalid:         "JSON 无效",
	CodeToolBase64Invalid:       "Base64 无效",
	CodeToolTimestampInvalid:    "时间戳无效",
	CodeToolFailed:              "工具执行失败",
	CodeToolTextInvalid:         "文本处理参数无效",
	CodeToolRegexInvalid:        "正则无效",
	CodeToolUnitInvalid:         "单位换算参数无效",
	CodeToolColorInvalid:        "颜色值无效",
	CodeToolPasswordInvalid:     "密码生成参数无效",
	CodeToolHashInvalid:         "哈希参数无效",
	CodeToolQRInvalid:           "二维码参数无效",
	CodeToolLotteryInvalid:      "抽签选项无效",
	CodeToolFunInvalid:          "娱乐工具参数无效",
	CodeToolDailyInvalid:        "生活工具参数无效",
	CodeSettingsDBFailed:        "数据库连接失败",
	CodeAuthFailed:              "用户名或密码错误",
	CodeAuthDisabled:            "账号已禁用",
	CodeUserNotFound:            "用户不存在",
	CodeUserExists:              "用户名已存在",
	CodeUserCreateFailed:        "创建用户失败",
	CodeUserUpdateFailed:        "更新用户失败",
	CodeUserListFailed:          "用户列表失败",
	CodeHabitNotFound:           "习惯不存在",
	CodeHabitCreateFailed:       "创建习惯失败",
	CodeHabitUpdateFailed:       "更新习惯失败",
	CodeHabitListFailed:         "习惯列表失败",
	CodeHabitDeleteFailed:       "删除习惯失败",
	CodeHabitCheckFailed:        "打卡失败",
	CodeHabitInvalid:            "习惯参数无效",
	CodeLedgerNotFound:          "流水不存在",
	CodeLedgerCreateFailed:      "创建流水失败",
	CodeLedgerUpdateFailed:      "更新流水失败",
	CodeLedgerListFailed:        "流水列表失败",
	CodeLedgerDeleteFailed:      "删除流水失败",
	CodeLedgerInvalid:           "记账参数无效",
	CodeLedgerCategoryNotFound:  "记账分类不存在",
	CodeLedgerCategoryInUse:     "分类仍有流水，无法删除",
	CodeLedgerCategoryFailed:    "记账分类操作失败",
	CodeAnniversaryNotFound:     "纪念日不存在",
	CodeAnniversaryCreateFailed: "创建纪念日失败",
	CodeAnniversaryUpdateFailed: "更新纪念日失败",
	CodeAnniversaryListFailed:   "纪念日列表失败",
	CodeAnniversaryDeleteFailed: "删除纪念日失败",
	CodeAnniversaryInvalid:      "纪念日参数无效",
}

func Message(code int) string {
	if m, ok := messages[code]; ok {
		return m
	}
	return "未知错误"
}
