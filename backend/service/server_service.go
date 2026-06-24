package service

import (
	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"
)

type ServerService struct{}

func NewServerService() *ServerService { return &ServerService{} }

type ServerSaveRequest struct {
	ID         uint64 `json:"id"`
	ServerName string `json:"serverName" binding:"required"`
	ServerNo   string `json:"serverNo" binding:"required"`
	Status     int8   `json:"status"`
}

type ChannelSaveRequest struct {
	ID          uint64 `json:"id"`
	ChannelName string `json:"channelName" binding:"required"`
	ChannelCode string `json:"channelCode" binding:"required"`
	Status      int8   `json:"status"`
}

func (s *ServerService) ListServers(pageNum, pageSize int) ([]model.GameServer, int64, error) {
	db := global.DB.Model(&model.GameServer{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameServer
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *ServerService) SaveServer(req ServerSaveRequest, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	row := model.GameServer{
		ServerName: req.ServerName,
		ServerNo:   req.ServerNo,
		Status:     req.Status,
		BaseModel:  model.BaseModel{Operator: operator},
	}
	if req.ID == 0 {
		return global.DB.Create(&row).Error
	}
	return global.DB.Model(&model.GameServer{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"server_name": req.ServerName,
		"server_no":   req.ServerNo,
		"status":      req.Status,
		"operator":    operator,
	}).Error
}

func (s *ServerService) ListChannels(pageNum, pageSize int) ([]model.GameChannel, int64, error) {
	db := global.DB.Model(&model.GameChannel{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameChannel
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *ServerService) SaveChannel(req ChannelSaveRequest, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	row := model.GameChannel{
		ChannelName: req.ChannelName,
		ChannelCode: req.ChannelCode,
		Status:      req.Status,
		BaseModel:   model.BaseModel{Operator: operator},
	}
	if req.ID == 0 {
		return global.DB.Create(&row).Error
	}
	return global.DB.Model(&model.GameChannel{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"channel_name": req.ChannelName,
		"channel_code": req.ChannelCode,
		"status":       req.Status,
		"operator":     operator,
	}).Error
}
