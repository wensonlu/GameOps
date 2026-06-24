package api

import (
	"strconv"

	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type PlayerAPI struct {
	service *service.PlayerService
}

func NewPlayerAPI() *PlayerAPI { return &PlayerAPI{service: service.NewPlayerService()} }

func (a *PlayerAPI) Accounts(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	uid, _ := strconv.ParseUint(c.Query("uid"), 10, 64)
	q := service.PlayerAccountQuery{
		UID:         uid,
		Mobile:      c.Query("mobile"),
		ChannelCode: c.Query("channelCode"),
		StartAt:     c.Query("startAt"),
		EndAt:       c.Query("endAt"),
	}
	list, total, err := a.service.ListAccounts(pageNum, pageSize, q)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *PlayerAPI) UpdateStatus(c *gin.Context) {
	var req service.PlayerStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.UpdateAccountStatus(req, middleware.AdminID(c), middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *PlayerAPI) Roles(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	uid, _ := strconv.ParseUint(c.Query("uid"), 10, 64)
	serverID, _ := strconv.ParseUint(c.Query("serverId"), 10, 64)
	minLevel, _ := strconv.Atoi(c.Query("minLevel"))
	q := service.PlayerRoleQuery{UID: uid, ServerID: serverID, MinLevel: minLevel}
	list, total, err := a.service.ListRoles(pageNum, pageSize, q)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *PlayerAPI) Assets(c *gin.Context) {
	uid, _ := strconv.ParseUint(c.Param("uid"), 10, 64)
	list, err := a.service.AssetSnapshot(uid)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

func (a *PlayerAPI) Logs(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	uid, _ := strconv.ParseUint(c.Query("uid"), 10, 64)
	list, total, err := a.service.Logs(pageNum, pageSize, uid)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}
