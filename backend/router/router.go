package router

import (
	"gameops/backend/api"
	"gameops/backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	authAPI := api.NewAuthAPI()
	r.POST("/api/auth/login", authAPI.Login)

	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth(), middleware.OperationLogger())
	protected.GET("/auth/current", authAPI.Current)

	dashboardAPI := api.NewDashboardAPI()
	protected.GET("/dashboard/stats", dashboardAPI.Stats)

	systemAPI := api.NewSystemAPI()
	protected.GET("/system/admins", systemAPI.Admins)
	protected.POST("/system/admins", middleware.ButtonPermission("system:admin:create"), systemAPI.SaveAdmin)
	protected.PUT("/system/admins", middleware.ButtonPermission("system:admin:update"), systemAPI.SaveAdmin)
	protected.POST("/system/admins/:id/reset-password", middleware.ButtonPermission("system:admin:update"), systemAPI.ResetPassword)
	protected.GET("/system/roles", systemAPI.Roles)
	protected.POST("/system/roles", middleware.ButtonPermission("system:role:bind"), systemAPI.SaveRole)
	protected.PUT("/system/roles", middleware.ButtonPermission("system:role:bind"), systemAPI.SaveRole)
	protected.GET("/system/menus", systemAPI.Menus)
	protected.POST("/system/menus", middleware.ButtonPermission("system:menu:view"), systemAPI.SaveMenu)
	protected.PUT("/system/menus", middleware.ButtonPermission("system:menu:view"), systemAPI.SaveMenu)

	playerAPI := api.NewPlayerAPI()
	protected.GET("/players/accounts", playerAPI.Accounts)
	protected.POST("/players/accounts/status", middleware.ButtonPermission("player:account:status"), playerAPI.UpdateStatus)
	protected.GET("/players/roles", playerAPI.Roles)
	protected.GET("/players/assets/:uid", playerAPI.Assets)
	protected.GET("/players/logs", playerAPI.Logs)

	orderAPI := api.NewOrderAPI()
	protected.GET("/orders/recharges", orderAPI.Recharges)
	protected.POST("/orders/refund", middleware.ButtonPermission("order:recharge:refund"), orderAPI.Refund)
	protected.GET("/orders/stats", orderAPI.Stats)

	gmAPI := api.NewGMAPI()
	protected.POST("/gm/items/send", middleware.ButtonPermission("gm:item:send"), gmAPI.SendItem)
	protected.GET("/gm/mails", gmAPI.Mails)
	protected.POST("/gm/mails/send", middleware.ButtonPermission("gm:mail:send"), gmAPI.SendMail)
	protected.GET("/gm/announcements", gmAPI.Announcements)
	protected.POST("/gm/announcements", middleware.ButtonPermission("gm:announcement:view"), gmAPI.SaveAnnouncement)
	protected.PUT("/gm/announcements", middleware.ButtonPermission("gm:announcement:view"), gmAPI.SaveAnnouncement)

	serverAPI := api.NewServerAPI()
	protected.GET("/servers", serverAPI.Servers)
	protected.POST("/servers", serverAPI.SaveServer)
	protected.PUT("/servers", serverAPI.SaveServer)
	protected.GET("/channels", serverAPI.Channels)
	protected.POST("/channels", serverAPI.SaveChannel)
	protected.PUT("/channels", serverAPI.SaveChannel)

	welfareAPI := api.NewWelfareAPI()
	protected.GET("/welfare/tasks", welfareAPI.Tasks)
	protected.POST("/welfare/tasks", middleware.ButtonPermission("welfare:task:create"), welfareAPI.Create)
	protected.POST("/welfare/tasks/:id/cancel", middleware.ButtonPermission("welfare:task:cancel"), welfareAPI.Cancel)
	protected.GET("/welfare/tasks/:id/progress", welfareAPI.Progress)
	protected.GET("/welfare/tasks/:id/failures", welfareAPI.Failures)
	protected.POST("/welfare/tasks/:id/retry", middleware.ButtonPermission("welfare:task:retry"), welfareAPI.Retry)

	return r
}
