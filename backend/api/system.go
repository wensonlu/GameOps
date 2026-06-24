package api

import (
	"strconv"

	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type SystemAPI struct {
	service *service.SystemService
}

func NewSystemAPI() *SystemAPI { return &SystemAPI{service: service.NewSystemService()} }

func (a *SystemAPI) Admins(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	list, total, err := a.service.ListAdmins(pageNum, pageSize, c.Query("username"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *SystemAPI) SaveAdmin(c *gin.Context) {
	var req service.AdminSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.CreateOrUpdateAdmin(req, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *SystemAPI) ResetPassword(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.ResetPassword(id, req.Password, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *SystemAPI) Roles(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	list, total, err := a.service.ListRoles(pageNum, pageSize, c.Query("keyword"))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *SystemAPI) SaveRole(c *gin.Context) {
	var req service.RoleSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.CreateOrUpdateRole(req, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *SystemAPI) Menus(c *gin.Context) {
	list, err := a.service.ListMenus()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

func (a *SystemAPI) SaveMenu(c *gin.Context) {
	var req service.MenuSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.CreateOrUpdateMenu(req, middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}
