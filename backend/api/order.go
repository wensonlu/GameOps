package api

import (
	"strconv"

	"gameops/backend/middleware"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type OrderAPI struct {
	service *service.OrderService
}

func NewOrderAPI() *OrderAPI { return &OrderAPI{service: service.NewOrderService()} }

func (a *OrderAPI) Recharges(c *gin.Context) {
	pageNum, pageSize := utils.PageParams(c)
	uid, _ := strconv.ParseUint(c.Query("uid"), 10, 64)
	payStatus, _ := strconv.Atoi(c.Query("payStatus"))
	q := service.RechargeQuery{
		OrderNo:     c.Query("orderNo"),
		UID:         uid,
		ChannelCode: c.Query("channelCode"),
		PayStatus:   payStatus,
	}
	list, total, err := a.service.ListRecharges(pageNum, pageSize, q)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Page(c, list, total, pageNum, pageSize)
}

func (a *OrderAPI) Refund(c *gin.Context) {
	var req service.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if err := a.service.Refund(req, middleware.AdminID(c), middleware.Username(c)); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}

func (a *OrderAPI) Stats(c *gin.Context) {
	stats, err := a.service.FinanceStats()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, stats)
}
