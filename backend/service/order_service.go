package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderService struct{}

func NewOrderService() *OrderService { return &OrderService{} }

type RechargeQuery struct {
	OrderNo     string
	UID         uint64
	ChannelCode string
	PayStatus   int
}

type RefundRequest struct {
	OrderNo string `json:"orderNo" binding:"required"`
	Reason  string `json:"reason" binding:"required"`
}

func (s *OrderService) ListRecharges(pageNum, pageSize int, q RechargeQuery) ([]model.RechargeOrder, int64, error) {
	db := global.DB.Model(&model.RechargeOrder{})
	if q.OrderNo != "" {
		db = db.Where("order_no = ?", q.OrderNo)
	}
	if q.UID > 0 {
		db = db.Where("uid = ?", q.UID)
	}
	if q.ChannelCode != "" {
		db = db.Where("channel_code = ?", q.ChannelCode)
	}
	if q.PayStatus > 0 {
		db = db.Where("pay_status = ?", q.PayStatus)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.RechargeOrder
	err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error
	return list, total, err
}

func (s *OrderService) Refund(req RefundRequest, adminID uint64, operator string) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		var order model.RechargeOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", req.OrderNo).First(&order).Error; err != nil {
			return err
		}
		if order.PayStatus != 2 {
			return errors.New("只有已支付订单可退款")
		}
		refund := model.RefundOrder{
			RefundNo:  fmt.Sprintf("RF%d%d", time.Now().UnixNano(), adminID),
			OrderNo:   order.OrderNo,
			UID:       order.UID,
			Amount:    order.Amount,
			Reason:    req.Reason,
			AdminID:   adminID,
			Status:    1,
			BaseModel: model.BaseModel{Operator: operator},
		}
		if err := tx.Create(&refund).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.RechargeOrder{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"pay_status": 3,
			"operator":   operator,
		}).Error; err != nil {
			return err
		}
		detail, _ := json.Marshal(refund)
		return tx.Create(&model.PlayerGMLog{
			UID:       order.UID,
			AdminID:   adminID,
			Action:    "order_refund",
			Reason:    req.Reason,
			Detail:    string(detail),
			BaseModel: model.BaseModel{Operator: operator},
		}).Error
	})
}

type FinanceStats struct {
	TodayRecharge float64 `json:"todayRecharge"`
	TodayPayers   int64   `json:"todayPayers"`
	TotalOrders   int64   `json:"totalOrders"`
}

func (s *OrderService) FinanceStats() (*FinanceStats, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	var stats FinanceStats
	if err := global.DB.Model(&model.RechargeOrder{}).
		Where("pay_status = ? AND paid_at >= ?", 2, start).
		Select("COALESCE(SUM(amount),0)").Scan(&stats.TodayRecharge).Error; err != nil {
		return nil, err
	}
	if err := global.DB.Model(&model.RechargeOrder{}).
		Where("pay_status = ? AND paid_at >= ?", 2, start).
		Distinct("uid").Count(&stats.TodayPayers).Error; err != nil {
		return nil, err
	}
	if err := global.DB.Model(&model.RechargeOrder{}).Count(&stats.TotalOrders).Error; err != nil {
		return nil, err
	}
	return &stats, nil
}
