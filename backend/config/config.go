package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App   AppConfig
	MySQL MySQLConfig
	Redis RedisConfig
	JWT   JWTConfig
	Task  TaskConfig
}

type AppConfig struct {
	Env  string
	Port string
}

type MySQLConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	DBName       string
	MaxIdleConns int
	MaxOpenConns int
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret string
	Expire time.Duration
}

type TaskConfig struct {
	ScanInterval time.Duration
	BatchSize    int
	Concurrency  int
	LockTTL      time.Duration
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Env:  env("APP_ENV", "dev"),
			Port: env("APP_PORT", "8080"),
		},
		MySQL: MySQLConfig{
			Host:         env("MYSQL_HOST", "127.0.0.1"),
			Port:         env("MYSQL_PORT", "3306"),
			User:         env("MYSQL_USER", "root"),
			Password:     env("MYSQL_PASSWORD", "123456"),
			DBName:       env("MYSQL_DB", "game_ops"),
			MaxIdleConns: envInt("MYSQL_MAX_IDLE", 10),
			MaxOpenConns: envInt("MYSQL_MAX_OPEN", 50),
		},
		Redis: RedisConfig{
			Addr:     env("REDIS_ADDR", "127.0.0.1:6379"),
			Password: env("REDIS_PASSWORD", ""),
			DB:       envInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret: env("JWT_SECRET", "game-ops-dev-secret"),
			Expire: time.Duration(envPositiveInt("JWT_EXPIRE_HOURS", 24)) * time.Hour,
		},
		Task: TaskConfig{
			ScanInterval: time.Duration(envPositiveInt("TASK_SCAN_SECONDS", 10)) * time.Second,
			BatchSize:    envPositiveInt("TASK_BATCH_SIZE", 500),
			Concurrency:  envPositiveInt("TASK_CONCURRENCY", 20),
			LockTTL:      time.Duration(envPositiveInt("TASK_LOCK_SECONDS", 300)) * time.Second,
		},
	}
}

func (m MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai",
		m.User, m.Password, m.Host, m.Port, m.DBName)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func envPositiveInt(key string, fallback int) int {
	value := envInt(key, fallback)
	if value <= 0 {
		return fallback
	}
	return value
}
