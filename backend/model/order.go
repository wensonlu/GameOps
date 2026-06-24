package model

import "time"

type RechargeOrder struct {
	BaseModel
	OrderNo     string     `gorm:"size:64;uniqueIndex" json:"orderNo"`
	UID         uint64     `gorm:"index" json:"uid"`
	ChannelCode string     `gorm:"size:64;index" json:"channelCode"`
	Amount      float64    `gorm:"type:decimal(10,2)" json:"amount"`
	PayStatus   int8       `json:"payStatus"`
	PaidAt      *time.Time `json:"paidAt"`
}

func (RechargeOrder) TableName() string { return "recharge_order" }

type RefundOrder struct {
	BaseModel
	RefundNo string  `gorm:"size:64;uniqueIndex" json:"refundNo"`
	OrderNo  string  `gorm:"size:64;index" json:"orderNo"`
	UID      uint64  `gorm:"index" json:"uid"`
	Amount   float64 `gorm:"type:decimal(10,2)" json:"amount"`
	Reason   string  `gorm:"size:255" json:"reason"`
	AdminID  uint64  `json:"adminId"`
	Status   int8    `json:"status"`
}

func (RefundOrder) TableName() string { return "refund_order" }
