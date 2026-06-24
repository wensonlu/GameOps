package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gameops/backend/config"
	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/router"
	"gameops/backend/task"
	"gameops/backend/utils"
)

func main() {
	time.Local = mustShanghai()
	global.Config = config.Load()

	db, err := config.InitDB(global.Config.MySQL)
	if err != nil {
		log.Fatalf("init mysql failed: %v", err)
	}
	global.DB = db

	redisClient, err := config.InitRedis(global.Config.Redis)
	if err != nil {
		log.Fatalf("init redis failed: %v", err)
	}
	global.Redis = redisClient

	ensureDefaultAdminPassword()

	scheduler := task.NewScheduler()
	scheduler.Start()

	engine := router.Setup()
	server := &http.Server{
		Addr:    ":" + global.Config.App.Port,
		Handler: engine,
	}

	go func() {
		log.Printf("game ops backend listening on :%s", global.Config.App.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	scheduler.Stop()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	_ = redisClient.Close()
}

func mustShanghai() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("Asia/Shanghai", 8*3600)
	}
	return loc
}

func ensureDefaultAdminPassword() {
	var admin model.SysAdmin
	if err := global.DB.Where("username = ?", "admin").First(&admin).Error; err != nil {
		return
	}
	if admin.Password == "123456" {
		hash, err := utils.HashPassword("123456")
		if err == nil {
			_ = global.DB.Model(&admin).Update("password", hash).Error
		}
	}
}
