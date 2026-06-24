package api

import (
	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type ServerAPI struct {
	service *service.ServerService
}

func NewServerAPI() *ServerAPI { return &ServerAPI{service: service.NewServerService()} }

func (a *ServerAPI) Servers(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	list, total, err := a.service.ListServers(pageNum, pageSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *ServerAPI) SaveServer(c *gin.Context) {
	var req service.ServerSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.SaveServer(req, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *ServerAPI) Channels(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	list, total, err := a.service.ListChannels(pageNum, pageSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *ServerAPI) SaveChannel(c *gin.Context) {
	var req service.ChannelSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.SaveChannel(req, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}
