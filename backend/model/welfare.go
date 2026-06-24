package model

import "time"

const (
	WelfareStatusPending  int8 = 1
	WelfareStatusRunning  int8 = 2
	WelfareStatusSuccess  int8 = 3
	WelfareStatusFailed   int8 = 4
	WelfareStatusCanceled int8 = 5
	WelfareStatusStopped  int8 = 6
)

const (
	WelfareScopeAll       int8 = 1
	WelfareScopeChannel   int8 = 2
	WelfareScopeServer    int8 = 3
	WelfareScopeMinLevel  int8 = 4
	WelfareScopeRetryUIDs int8 = 5
)

type GameWelfareTask struct {
	BaseModel
	TaskName        string    `gorm:"size:128" json:"taskName"`
	ScopeType       int8      `json:"scopeType"`
	ChannelCode     string    `gorm:"size:64;index" json:"channelCode"`
	ServerID        uint64    `gorm:"index" json:"serverId"`
	MinLevel        int       `gorm:"index" json:"minLevel"`
	TargetUIDs      string    `json:"targetUids"`
	MailTitle       string    `gorm:"size:128" json:"mailTitle"`
	MailContent     string    `json:"mailContent"`
	ExecMode        int8      `json:"execMode"`
	ExecuteAt       time.Time `gorm:"index" json:"executeAt"`
	LimitCount      int       `json:"limitCount"`
	Status          int8      `gorm:"index" json:"status"`
	RetryFromTaskID uint64    `json:"retryFromTaskId"`
	TotalCount      int       `json:"totalCount"`
	SuccessCount    int       `json:"successCount"`
	FailCount       int       `json:"failCount"`
	FailReason      string    `gorm:"size:255" json:"failReason"`
	CreatedBy       uint64    `json:"createdBy"`
	Items           []GameWelfareItem `gorm:"foreignKey:TaskID" json:"items"`
}

func (GameWelfareTask) TableName() string { return "game_welfare_task" }

type GameWelfareFail struct {
	BaseModel
	TaskID     uint64 `gorm:"index" json:"taskId"`
	UID        uint64 `gorm:"index" json:"uid"`
	RoleID     uint64 `json:"roleId"`
	Reason     string `gorm:"size:255" json:"reason"`
	RetryCount int    `json:"retryCount"`
	Status     int8   `json:"status"`
}

func (GameWelfareFail) TableName() string { return "game_welfare_fail" }

type GameWelfareItem struct {
	BaseModel
	TaskID   uint64 `gorm:"index" json:"taskId"`
	ItemID   uint64 `gorm:"index" json:"itemId"`
	ItemName string `gorm:"size:64" json:"itemName"`
	Amount   int64  `json:"amount"`
}

func (GameWelfareItem) TableName() string { return "game_welfare_item" }
