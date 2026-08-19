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

func HabitList(c *gin.Context) {
	var req request.HabitListReq
	if !bind.Query(c, &req) {
		return
	}
	enabledOnly := req.Enabled != nil && *req.Enabled == 1
	data, code, err := service.ListHabits(middleware.CurrentUserID(c), enabledOnly)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func HabitCreate(c *gin.Context) {
	var req request.HabitCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	weekdays := int8(127)
	if req.Weekdays != nil {
		weekdays = *req.Weekdays
	}
	target := 1
	if req.Target != nil {
		target = *req.Target
	}
	enabled := int8(1)
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	data, code, err := service.CreateHabit(
		middleware.CurrentUserID(c), req.Name, req.Icon, req.Freq, weekdays, target, req.Sort, enabled, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func HabitUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.HabitUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateHabit(
		middleware.CurrentUserID(c), id, req.Name, req.Icon, req.Freq, req.Weekdays, req.Target, req.Sort, req.Enabled, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func HabitDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteHabit(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func HabitCheck(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.HabitCheckReq
	if !bind.JSON(c, &req) {
		return
	}
	count := 0
	if req.Count != nil {
		count = *req.Count
	}
	data, code, err := service.CheckHabit(middleware.CurrentUserID(c), id, req.Day, count)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func HabitUncheck(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.HabitCheckReq
	if c.Request.ContentLength != 0 {
		if !bind.JSON(c, &req) {
			return
		}
	}
	code, err := service.UncheckHabit(middleware.CurrentUserID(c), id, req.Day)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func HabitCalendar(c *gin.Context) {
	var req request.HabitCalendarReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.HabitCalendar(middleware.CurrentUserID(c), req.Month, req.HabitID)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func HabitStats(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.HabitStatsReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.HabitStats(middleware.CurrentUserID(c), id, req.Days)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}
