package api

import (
	"strconv"

	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type GMAPI struct {
	service *service.GMService
}

func NewGMAPI() *GMAPI { return &GMAPI{service: service.NewGMService()} }

func (a *GMAPI) SendItem(c *gin.Context) {
	var req service.ItemSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.SendItem(req, middleware.AdminID(c), middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *GMAPI) SendMail(c *gin.Context) {
	var req service.MailSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.SendMail(req, middleware.AdminID(c), middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *GMAPI) Mails(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	uid, _ := strconv.ParseUint(c.Query("uid"), 10, 64)
	list, total, err := a.service.ListMails(pageNum, pageSize, uid)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *GMAPI) SaveAnnouncement(c *gin.Context) {
	var req service.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.SaveAnnouncement(req, middleware.AdminID(c), middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *GMAPI) Announcements(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	list, total, err := a.service.ListAnnouncements(pageNum, pageSize)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}
