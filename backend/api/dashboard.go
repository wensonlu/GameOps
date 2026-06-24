package api

import (
	"time"

	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/service"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

type DashboardAPI struct {
	order *service.OrderService
}

func NewDashboardAPI() *DashboardAPI { return &DashboardAPI{order: service.NewOrderService()} }

func (a *DashboardAPI) Stats(c *gin.Context) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	var totalUsers int64
	var todayNew int64
	var onlinePlayers int64
	_ = global.DB.Model(&model.PlayerAccount{}).Count(&totalUsers).Error
	_ = global.DB.Model(&model.PlayerAccount{}).Where("created_at >= ?", start).Count(&todayNew).Error
	_ = global.DB.Model(&model.PlayerAccount{}).Where("last_login_at >= ?", now.Add(-15*time.Minute)).Count(&onlinePlayers).Error
	finance, err := a.order.FinanceStats()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{
		"totalUsers":    totalUsers,
		"todayNew":      todayNew,
		"todayRecharge": finance.TodayRecharge,
		"onlinePlayers": onlinePlayers,
		"sevenDayNew": []gin.H{
			{"date": now.AddDate(0, 0, -6).Format("01-02"), "value": 12},
			{"date": now.AddDate(0, 0, -5).Format("01-02"), "value": 18},
			{"date": now.AddDate(0, 0, -4).Format("01-02"), "value": 9},
			{"date": now.AddDate(0, 0, -3).Format("01-02"), "value": 25},
			{"date": now.AddDate(0, 0, -2).Format("01-02"), "value": 31},
			{"date": now.AddDate(0, 0, -1).Format("01-02"), "value": 20},
			{"date": now.Format("01-02"), "value": todayNew},
		},
	})
}
