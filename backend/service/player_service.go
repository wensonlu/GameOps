package service

import (
	"encoding/json"

	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"

	"gorm.io/gorm"
)

type PlayerService struct{}

func NewPlayerService() *PlayerService { return &PlayerService{} }

type PlayerAccountQuery struct {
	UID         uint64
	Mobile      string
	ChannelCode string
	StartAt     string
	EndAt       string
}

type PlayerStatusRequest struct {
	UID        uint64 `json:"uid" binding:"required"`
	Status     int8   `json:"status"`
	MuteStatus int8   `json:"muteStatus"`
	Reason     string `json:"reason" binding:"required"`
}

func (s *PlayerService) ListAccounts(pageNum, pageSize int, q PlayerAccountQuery) ([]model.PlayerAccount, int64, error) {
	db := global.DB.Model(&model.PlayerAccount{})
	if q.UID > 0 {
		db = db.Where("uid = ?", q.UID)
	}
	if q.Mobile != "" {
		db = db.Where("mobile LIKE ?", "%"+q.Mobile+"%")
	}
	if q.ChannelCode != "" {
		db = db.Where("channel_code = ?", q.ChannelCode)
	}
	if q.StartAt != "" {
		db = db.Where("created_at >= ?", q.StartAt)
	}
	if q.EndAt != "" {
		db = db.Where("created_at <= ?", q.EndAt)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.PlayerAccount
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *PlayerService) UpdateAccountStatus(req PlayerStatusRequest, adminID uint64, operator string) error {
	var account model.PlayerAccount
	if err := global.DB.Where("uid = ?", req.UID).First(&account).Error; err != nil {
		return err
	}
	updates := map[string]interface{}{"ban_reason": req.Reason, "operator": operator}
	if req.Status > 0 {
		updates["status"] = req.Status
	}
	if req.MuteStatus > 0 {
		updates["mute_status"] = req.MuteStatus
	}
	detail, _ := json.Marshal(updates)
	return global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.PlayerAccount{}).Where("uid = ?", req.UID).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Create(&model.PlayerGMLog{
			UID:       req.UID,
			AdminID:   adminID,
			Action:    "account_status",
			Reason:    req.Reason,
			Detail:    string(detail),
			BaseModel: model.BaseModel{Operator: operator},
		}).Error
	})
}

type PlayerRoleQuery struct {
	UID      uint64
	ServerID uint64
	MinLevel int
}

func (s *PlayerService) ListRoles(pageNum, pageSize int, q PlayerRoleQuery) ([]model.PlayerRole, int64, error) {
	db := global.DB.Model(&model.PlayerRole{}).Preload("Account")
	if q.UID > 0 {
		db = db.Where("uid = ?", q.UID)
	}
	if q.ServerID > 0 {
		db = db.Where("server_id = ?", q.ServerID)
	}
	if q.MinLevel > 0 {
		db = db.Where("level >= ?", q.MinLevel)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.PlayerRole
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *PlayerService) AssetSnapshot(uid uint64) ([]model.PlayerAssetSnapshot, error) {
	var list []model.PlayerAssetSnapshot
	err := global.DB.Where("uid = ?", uid).Find(&list).Error
	return list, err
}

func (s *PlayerService) Logs(pageNum, pageSize int, uid uint64) ([]model.PlayerGMLog, int64, error) {
	db := global.DB.Model(&model.PlayerGMLog{})
	if uid > 0 {
		db = db.Where("uid = ?", uid)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.PlayerGMLog
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}
