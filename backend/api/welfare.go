package api

import (
	"strconv"

	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type WelfareAPI struct {
	service *service.WelfareService
}

func NewWelfareAPI() *WelfareAPI { return &WelfareAPI{service: service.NewWelfareService()} }

func (a *WelfareAPI) Tasks(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	status, _ := strconv.Atoi(c.Query("status"))
	q := service.WelfareListQuery{
		Status:  status,
		StartAt: c.Query("startAt"),
		EndAt:   c.Query("endAt"),
	}
	list, total, err := a.service.ListTasks(pageNum, pageSize, q)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *WelfareAPI) Create(c *gin.Context) {
	var req service.WelfareCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	task, err := a.service.CreateTask(req, middleware.AdminID(c), middleware.Username(c))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, task)
}

func (a *WelfareAPI) Cancel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := a.service.CancelTask(id, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *WelfareAPI) Progress(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	progress, err := a.service.Progress(c.Request.Context(), id)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, progress)
}

func (a *WelfareAPI) Failures(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	list, total, err := a.service.Failures(pageNum, pageSize, id)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *WelfareAPI) Retry(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	task, err := a.service.RetryFailures(id, middleware.AdminID(c), middleware.Username(c))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, task)
}
