package api

import (
	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type AuthAPI struct {
	service *service.AuthService
}

func NewAuthAPI() *AuthAPI {
	return &AuthAPI{service: service.NewAuthService()}
}

func (a *AuthAPI) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	resp, err := a.service.Login(req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, resp)
}

func (a *AuthAPI) Current(c *gin.Context) {
	resp, err := a.service.Current(middleware.AdminID(c))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, resp)
}
