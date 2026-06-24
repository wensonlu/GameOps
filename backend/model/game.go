package model

import "time"

type GameMail struct {
	BaseModel
	UID           uint64 `gorm:"index" json:"uid"`
	RoleID        uint64 `json:"roleId"`
	ServerID      uint64 `gorm:"index" json:"serverId"`
	Title         string `gorm:"size:128" json:"title"`
	Content       string `json:"content"`
	SendType      int8   `json:"sendType"`
	Status        int8   `json:"status"`
	WelfareTaskID uint64 `gorm:"index" json:"welfareTaskId"`
	AdminID       uint64 `json:"adminId"`
	Items         []GameMailItem `gorm:"foreignKey:MailID" json:"items,omitempty"`
}

func (GameMail) TableName() string { return "game_mail" }

type GameMailItem struct {
	BaseModel
	MailID   uint64 `gorm:"index" json:"mailId"`
	ItemID   uint64 `gorm:"index" json:"itemId"`
	ItemName string `gorm:"size:64" json:"itemName"`
	Amount   int64  `json:"amount"`
}

func (GameMailItem) TableName() string { return "game_mail_item" }

type GameAnnouncement struct {
	BaseModel
	Title   string     `gorm:"size:128" json:"title"`
	Content string     `json:"content"`
	Popup   int8       `json:"popup"`
	Status  int8       `json:"status"`
	StartAt *time.Time `json:"startAt"`
	EndAt   *time.Time `json:"endAt"`
	AdminID uint64     `json:"adminId"`
}

func (GameAnnouncement) TableName() string { return "game_announcement" }

type GameServer struct {
	BaseModel
	ServerName string     `gorm:"size:64" json:"serverName"`
	ServerNo   string     `gorm:"size:64;uniqueIndex" json:"serverNo"`
	OpenAt     *time.Time `json:"openAt"`
	Status     int8       `json:"status"`
}

func (GameServer) TableName() string { return "game_server" }

type GameChannel struct {
	BaseModel
	ChannelName string `gorm:"size:64" json:"channelName"`
	ChannelCode string `gorm:"size:64;uniqueIndex" json:"channelCode"`
	Status      int8   `json:"status"`
}

func (GameChannel) TableName() string { return "game_channel" }
