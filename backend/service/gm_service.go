package service

import (
	"encoding/json"
	"errors"

	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"

	"gorm.io/gorm"
)

type GMService struct{}

func NewGMService() *GMService { return &GMService{} }

type ItemSendRequest struct {
	UID      uint64 `json:"uid" binding:"required"`
	ItemID   uint64 `json:"itemId" binding:"required"`
	ItemName string `json:"itemName" binding:"required"`
	Amount   int64  `json:"amount" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
}

type MailSendRequest struct {
	UID      uint64            `json:"uid"`
	ServerID uint64            `json:"serverId"`
	Title    string            `json:"title" binding:"required"`
	Content  string            `json:"content" binding:"required"`
	Items    []WelfareItemInput `json:"items"`
}

type AnnouncementRequest struct {
	ID      uint64 `json:"id"`
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Popup   int8   `json:"popup"`
	Status  int8   `json:"status"`
}

func (s *GMService) SendItem(req ItemSendRequest, adminID uint64, operator string) error {
	if req.Amount <= 0 {
		return errors.New("数量必须大于0")
	}
	var role model.PlayerRole
	if err := global.DB.Where("uid = ?", req.UID).Order("id asc").First(&role).Error; err != nil {
		return err
	}
	return global.DB.Transaction(func(tx *gorm.DB) error {
		mail := model.GameMail{
			UID:       req.UID,
			RoleID:    role.ID,
			ServerID:  role.ServerID,
			Title:     "GM道具发放",
			Content:   req.Reason,
			SendType:  1,
			Status:    1,
			AdminID:   adminID,
			BaseModel: model.BaseModel{Operator: operator},
		}
		if err := tx.Create(&mail).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.GameMailItem{
			MailID:    mail.ID,
			ItemID:    req.ItemID,
			ItemName:  req.ItemName,
			Amount:    req.Amount,
			BaseModel: model.BaseModel{Operator: operator},
		}).Error; err != nil {
			return err
		}
		detail, _ := json.Marshal(req)
		return tx.Create(&model.PlayerGMLog{
			UID:       req.UID,
			RoleID:    role.ID,
			AdminID:   adminID,
			Action:    "gm_item_send",
			Reason:    req.Reason,
			Detail:    string(detail),
			BaseModel: model.BaseModel{Operator: operator},
		}).Error
	})
}

func (s *GMService) SendMail(req MailSendRequest, adminID uint64, operator string) error {
	sendType := int8(3)
	if req.UID > 0 {
		sendType = 1
	} else if req.ServerID > 0 {
		sendType = 2
	}
	return global.DB.Transaction(func(tx *gorm.DB) error {
		mail := model.GameMail{
			UID:       req.UID,
			ServerID:  req.ServerID,
			Title:     req.Title,
			Content:   req.Content,
			SendType:  sendType,
			Status:    1,
			AdminID:   adminID,
			BaseModel: model.BaseModel{Operator: operator},
		}
		if err := tx.Create(&mail).Error; err != nil {
			return err
		}
		for _, item := range req.Items {
			if item.Amount <= 0 {
				return errors.New("附件数量必须大于0")
			}
			if err := tx.Create(&model.GameMailItem{
				MailID:    mail.ID,
				ItemID:    item.ItemID,
				ItemName:  item.ItemName,
				Amount:    item.Amount,
				BaseModel: model.BaseModel{Operator: operator},
			}).Error; err != nil {
				return err
			}
		}
		detail, _ := json.Marshal(req)
		return tx.Create(&model.PlayerGMLog{
			UID:       req.UID,
			AdminID:   adminID,
			Action:    "gm_mail_send",
			Reason:    req.Title,
			Detail:    string(detail),
			BaseModel: model.BaseModel{Operator: operator},
		}).Error
	})
}

func (s *GMService) ListMails(pageNum, pageSize int, uid uint64) ([]model.GameMail, int64, error) {
	db := global.DB.Model(&model.GameMail{}).Preload("Items")
	if uid > 0 {
		db = db.Where("uid = ?", uid)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameMail
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *GMService) SaveAnnouncement(req AnnouncementRequest, adminID uint64, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	if req.Popup == 0 {
		req.Popup = 1
	}
	row := model.GameAnnouncement{
		Title:     req.Title,
		Content:   req.Content,
		Popup:     req.Popup,
		Status:    req.Status,
		AdminID:   adminID,
		BaseModel: model.BaseModel{Operator: operator},
	}
	if req.ID == 0 {
		return global.DB.Create(&row).Error
	}
	return global.DB.Model(&model.GameAnnouncement{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"title":    req.Title,
		"content":  req.Content,
		"popup":    req.Popup,
		"status":   req.Status,
		"admin_id": adminID,
		"operator": operator,
	}).Error
}

func (s *GMService) ListAnnouncements(pageNum, pageSize int) ([]model.GameAnnouncement, int64, error) {
	db := global.DB.Model(&model.GameAnnouncement{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.GameAnnouncement
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}
