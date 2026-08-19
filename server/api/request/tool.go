package request

type ToolJSONReq struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode"`
}

type ToolTimestampReq struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode"`
}

type ToolBase64Req struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode"`
}

type ToolTextStatReq struct {
	Raw string `json:"raw"`
}

type ToolTextCaseReq struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode" binding:"required"`
}

type ToolURLCodecReq struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode" binding:"required"`
}

type ToolMarkdownReq struct {
	Raw string `json:"raw"`
}

type ToolPomodoroReq struct {
	Action string `json:"action" binding:"required"`
}

type ToolLotteryReq struct {
	Raw string `json:"raw" binding:"required"`
}

type ToolUnitConvReq struct {
	Value float64 `json:"value"`
	From  string  `json:"from" binding:"required"`
	To    string  `json:"to" binding:"required"`
	Kind  string  `json:"kind" binding:"required"`
}

type ToolColorReq struct {
	Raw  string `json:"raw" binding:"required"`
	Mode string `json:"mode"`
}

type ToolQRCodeReq struct {
	Raw string `json:"raw" binding:"required"`
}

type ToolHashReq struct {
	Raw  string `json:"raw" binding:"required"`
	Algo string `json:"algo"`
}

type ToolPasswordReq struct {
	Length     int  `json:"length" binding:"required,gte=4,lte=128"`
	Upper      bool `json:"upper"`
	Lower      bool `json:"lower"`
	Digits     bool `json:"digits"`
	Symbols    bool `json:"symbols"`
	ExcludeAmb bool `json:"excludeAmb"`
}

type ToolRegexReq struct {
	Pattern string `json:"pattern" binding:"required"`
	Raw     string `json:"raw"`
	Flags   string `json:"flags"`
}

type ToolDiceReq struct {
	Count int `json:"count" binding:"required,gte=1,lte=100"`
	Sides int `json:"sides" binding:"required,gte=2,lte=1000"`
}

type ToolCoinReq struct{}

type ToolPickNameReq struct {
	Raw string `json:"raw" binding:"required"`
}

type ToolRPSReq struct {
	Choice string `json:"choice" binding:"required"`
}

type ToolNumberGuessReq struct {
	Action string `json:"action" binding:"required"`
	Low    int    `json:"low"`
	High   int    `json:"high"`
	Target int    `json:"target"`
	Guess  int    `json:"guess"`
}

type ToolMemoryReq struct {
	Pairs int `json:"pairs" binding:"omitempty,gte=2,lte=24"`
}

type ToolFortuneReq struct {
	Name string `json:"name"`
	Date string `json:"date" binding:"required"`
}

type ToolIdiomChainReq struct {
	Action   string `json:"action" binding:"required"`
	Previous string `json:"previous"`
	Word     string `json:"word"`
}

type ToolBMIReq struct {
	HeightCm float64 `json:"heightCm" binding:"required,gt=0"`
	WeightKg float64 `json:"weightKg" binding:"required,gt=0"`
}

type ToolMortgageReq struct {
	Principal  float64 `json:"principal" binding:"required,gt=0"`
	AnnualRate float64 `json:"annualRate" binding:"required,gte=0"`
	Years      int     `json:"years" binding:"required,gte=1,lte=50"`
	Mode       string  `json:"mode" binding:"required"`
}

type ToolCountdownReq struct {
	Date string `json:"date" binding:"required"`
}

type ToolAgeZodiacReq struct {
	Birthday string `json:"birthday" binding:"required"`
}

type ToolWorldClockReq struct {
	Zones string `json:"zones" binding:"required"`
}

type ToolTipSplitReq struct {
	Bill   float64 `json:"bill" binding:"required,gte=0"`
	TipPct float64 `json:"tipPct" binding:"gte=0"`
	People int     `json:"people" binding:"required,gte=1"`
}

type ToolWaterReq struct {
	IntervalMin int `json:"intervalMin" binding:"required,gte=1"`
}

type ToolKinshipReq struct {
	Chain string `json:"chain" binding:"required"`
}
