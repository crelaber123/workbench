package request

type HabitListReq struct {
	Enabled *int8 `form:"enabled" binding:"omitempty,oneof=0 1"`
}

type HabitCreateReq struct {
	Name     string `json:"name" binding:"required"`
	Icon     string `json:"icon"`
	Freq     string `json:"freq" binding:"omitempty,oneof=daily weekly"`
	Weekdays *int8  `json:"weekdays"`
	Target   *int   `json:"target" binding:"omitempty,gte=1"`
	Sort     int    `json:"sort"`
	Enabled  *int8  `json:"enabled" binding:"omitempty,oneof=0 1"`
	Note     string `json:"note"`
}

type HabitUpdateReq struct {
	Name     *string `json:"name" binding:"omitempty,min=1"`
	Icon     *string `json:"icon"`
	Freq     *string `json:"freq" binding:"omitempty,oneof=daily weekly"`
	Weekdays *int8   `json:"weekdays"`
	Target   *int    `json:"target" binding:"omitempty,gte=1"`
	Sort     *int    `json:"sort"`
	Enabled  *int8   `json:"enabled" binding:"omitempty,oneof=0 1"`
	Note     *string `json:"note"`
}

type HabitCheckReq struct {
	Day   string `json:"day"`
	Count *int   `json:"count" binding:"omitempty,gte=0"`
}

type HabitCalendarReq struct {
	Month   string `form:"month" binding:"required"`
	HabitID int64  `form:"habitId" binding:"gte=0"`
}

type HabitStatsReq struct {
	Days int `form:"days" binding:"omitempty,gte=1,lte=366"`
}

type LedgerCategoryCreateReq struct {
	Kind string `json:"kind" binding:"required,oneof=income expense"`
	Name string `json:"name" binding:"required"`
	Sort int    `json:"sort"`
}

type LedgerCategoryUpdateReq struct {
	Kind *string `json:"kind" binding:"omitempty,oneof=income expense"`
	Name *string `json:"name" binding:"omitempty,min=1"`
	Sort *int    `json:"sort"`
}

type LedgerCategoryListReq struct {
	Kind string `form:"kind" binding:"omitempty,oneof=income expense"`
}

type LedgerEntryListReq struct {
	CursorReq
	Kind       string `form:"kind" binding:"omitempty,oneof=income expense"`
	CategoryID int64  `form:"categoryId" binding:"gte=0"`
	Month      string `form:"month"`
}

type LedgerEntryCreateReq struct {
	Kind       string `json:"kind" binding:"required,oneof=income expense"`
	Amount     int64  `json:"amount" binding:"required,gt=0"`
	CategoryID int64  `json:"categoryId" binding:"required,gt=0"`
	OccurredOn string `json:"occurredOn" binding:"required"`
	Note       string `json:"note"`
}

type LedgerEntryUpdateReq struct {
	Kind       *string `json:"kind" binding:"omitempty,oneof=income expense"`
	Amount     *int64  `json:"amount" binding:"omitempty,gt=0"`
	CategoryID *int64  `json:"categoryId" binding:"omitempty,gt=0"`
	OccurredOn *string `json:"occurredOn" binding:"omitempty,min=1"`
	Note       *string `json:"note"`
}

type LedgerSummaryReq struct {
	Month string `form:"month" binding:"required"`
}

type AnniversaryCreateReq struct {
	Title      string `json:"title" binding:"required"`
	EventOn    string `json:"eventOn" binding:"required"`
	Cycle      string `json:"cycle" binding:"required,oneof=once yearly"`
	RemindDays *int   `json:"remindDays" binding:"omitempty,gte=0"`
	Note       string `json:"note"`
}

type AnniversaryUpdateReq struct {
	Title      *string `json:"title" binding:"omitempty,min=1"`
	EventOn    *string `json:"eventOn" binding:"omitempty,min=1"`
	Cycle      *string `json:"cycle" binding:"omitempty,oneof=once yearly"`
	RemindDays *int    `json:"remindDays" binding:"omitempty,gte=0"`
	Note       *string `json:"note"`
}

type AnniversaryListReq struct {
	Soon   int `form:"soon" binding:"omitempty,gte=0"`
	Within int `form:"within" binding:"omitempty,gte=0"`
}
