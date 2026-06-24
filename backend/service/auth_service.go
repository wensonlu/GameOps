package service

import (
	"errors"
	"time"

	"gameops/backend/global"
	"gameops/backend/middleware"
	"gameops/backend/model"
	"gameops/backend/utils"

	"gorm.io/gorm"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token       string   `json:"token"`
	AdminID     uint64   `json:"adminId"`
	Username    string   `json:"username"`
	Nickname    string   `json:"nickname"`
	Permissions []string `json:"permissions"`
}

type AuthService struct{}

func NewAuthService() *AuthService { return &AuthService{} }

func (s *AuthService) Login(req LoginRequest, ip, ua string) (*LoginResponse, error) {
	var admin model.SysAdmin
	err := global.DB.Where("username = ?", req.Username).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.writeLoginLog(0, req.Username, ip, ua, 2, "账号不存在")
		return nil, errors.New("账号或密码错误")
	}
	if err != nil {
		return nil, err
	}
	if admin.Status != 1 {
		s.writeLoginLog(admin.ID, admin.Username, ip, ua, 2, "账号已禁用")
		return nil, errors.New("账号已禁用")
	}
	if !utils.CheckPassword(admin.Password, req.Password) {
		s.writeLoginLog(admin.ID, admin.Username, ip, ua, 2, "密码错误")
		return nil, errors.New("账号或密码错误")
	}
	if admin.Password == req.Password {
		if hash, err := utils.HashPassword(req.Password); err == nil {
			_ = global.DB.Model(&admin).Update("password", hash).Error
		}
	}
	now := time.Now()
	_ = global.DB.Model(&admin).Update("last_login_at", now).Error
	s.writeLoginLog(admin.ID, admin.Username, ip, ua, 1, "登录成功")
	token, err := utils.GenerateToken(global.Config.JWT.Secret, global.Config.JWT.Expire, admin.ID, admin.Username)
	if err != nil {
		return nil, err
	}
	permissions, err := middleware.LoadPermissions(admin.ID)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		Token:       token,
		AdminID:     admin.ID,
		Username:    admin.Username,
		Nickname:    admin.Nickname,
		Permissions: permissions,
	}, nil
}

func (s *AuthService) Current(adminID uint64) (*LoginResponse, error) {
	var admin model.SysAdmin
	if err := global.DB.First(&admin, adminID).Error; err != nil {
		return nil, err
	}
	permissions, err := middleware.LoadPermissions(admin.ID)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		AdminID:     admin.ID,
		Username:    admin.Username,
		Nickname:    admin.Nickname,
		Permissions: permissions,
	}, nil
}

func (s *AuthService) writeLoginLog(adminID uint64, username, ip, ua string, status int8, message string) {
	logRow := model.SysLoginLog{
		AdminID:   adminID,
		Username:  username,
		IP:        ip,
		UserAgent: ua,
		Status:    status,
		Message:   message,
		BaseModel: model.BaseModel{Operator: username},
	}
	_ = global.DB.Create(&logRow).Error
}
