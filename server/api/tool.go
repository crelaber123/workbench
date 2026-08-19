package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/middleware"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func ToolJSON(c *gin.Context) {
	var req request.ToolJSONReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessJSON(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolTimestamp(c *gin.Context) {
	var req request.ToolTimestampReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessTimestamp(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolBase64(c *gin.Context) {
	var req request.ToolBase64Req
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessBase64(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolUUID(c *gin.Context) {
	data, code, err := service.ProcessUUID(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolTextStat(c *gin.Context) {
	var req request.ToolTextStatReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessTextStat(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolTextCase(c *gin.Context) {
	var req request.ToolTextCaseReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessTextCase(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolURLCodec(c *gin.Context) {
	var req request.ToolURLCodecReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessURLCodec(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolMarkdown(c *gin.Context) {
	var req request.ToolMarkdownReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessMarkdown(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolPomodoro(c *gin.Context) {
	var req request.ToolPomodoroReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessPomodoro(middleware.CurrentUserID(c), req.Action)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolLottery(c *gin.Context) {
	var req request.ToolLotteryReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessLottery(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolUnitConv(c *gin.Context) {
	var req request.ToolUnitConvReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessUnitConv(middleware.CurrentUserID(c), req.Value, req.From, req.To, req.Kind)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolColor(c *gin.Context) {
	var req request.ToolColorReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessColor(middleware.CurrentUserID(c), req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolQRCode(c *gin.Context) {
	var req request.ToolQRCodeReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessQRCode(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolHash(c *gin.Context) {
	var req request.ToolHashReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessHash(middleware.CurrentUserID(c), req.Raw, req.Algo)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolPassword(c *gin.Context) {
	var req request.ToolPasswordReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessPassword(middleware.CurrentUserID(c), req.Length, req.Upper, req.Lower, req.Digits, req.Symbols, req.ExcludeAmb)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolRegex(c *gin.Context) {
	var req request.ToolRegexReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessRegex(middleware.CurrentUserID(c), req.Pattern, req.Raw, req.Flags)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolDice(c *gin.Context) {
	var req request.ToolDiceReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessDice(middleware.CurrentUserID(c), req.Count, req.Sides)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolCoin(c *gin.Context) {
	data, code, err := service.ProcessCoin(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolPickName(c *gin.Context) {
	var req request.ToolPickNameReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessPickName(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolRPS(c *gin.Context) {
	var req request.ToolRPSReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessRPS(middleware.CurrentUserID(c), req.Choice)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolNumberGuess(c *gin.Context) {
	var req request.ToolNumberGuessReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessNumberGuess(middleware.CurrentUserID(c), req.Action, req.Low, req.High, req.Target, req.Guess)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolMemory(c *gin.Context) {
	var req request.ToolMemoryReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessMemory(middleware.CurrentUserID(c), req.Pairs)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolFortune(c *gin.Context) {
	var req request.ToolFortuneReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessFortune(middleware.CurrentUserID(c), req.Name, req.Date)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolIdiomChain(c *gin.Context) {
	var req request.ToolIdiomChainReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessIdiomChain(middleware.CurrentUserID(c), req.Action, req.Previous, req.Word)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolBMI(c *gin.Context) {
	var req request.ToolBMIReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessBMI(middleware.CurrentUserID(c), req.HeightCm, req.WeightKg)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolMortgage(c *gin.Context) {
	var req request.ToolMortgageReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessMortgage(middleware.CurrentUserID(c), req.Principal, req.AnnualRate, req.Years, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolCountdown(c *gin.Context) {
	var req request.ToolCountdownReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessCountdown(middleware.CurrentUserID(c), req.Date)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolAgeZodiac(c *gin.Context) {
	var req request.ToolAgeZodiacReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessAgeZodiac(middleware.CurrentUserID(c), req.Birthday)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolWorldClock(c *gin.Context) {
	var req request.ToolWorldClockReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessWorldClock(middleware.CurrentUserID(c), req.Zones)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolTipSplit(c *gin.Context) {
	var req request.ToolTipSplitReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessTipSplit(middleware.CurrentUserID(c), req.Bill, req.TipPct, req.People)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolWater(c *gin.Context) {
	var req request.ToolWaterReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessWater(middleware.CurrentUserID(c), req.IntervalMin)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolKinship(c *gin.Context) {
	var req request.ToolKinshipReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessKinship(middleware.CurrentUserID(c), req.Chain)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func SettingsTestDB(c *gin.Context) {
	data, code, err := service.TestDB()
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}
