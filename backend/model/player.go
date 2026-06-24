package model

import "time"

type PlayerAccount struct {
	BaseModel
	UID         uint64     `gorm:"uniqueIndex" json:"uid"`
	Mobile      string     `gorm:"size:32" json:"mobile"`
	ChannelCode string     `gorm:"size:64;index" json:"channelCode"`
	Status      int8       `json:"status"`
	MuteStatus  int8       `json:"muteStatus"`
	BanReason   string     `gorm:"size:255" json:"banReason"`
	RegisterIP  string     `gorm:"size:64" json:"registerIp"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
}

func (PlayerAccount) TableName() string { return "player_account" }

type PlayerRole struct {
	BaseModel
	UID      uint64 `gorm:"index" json:"uid"`
	RoleName string `gorm:"size:64" json:"roleName"`
	ServerID uint64 `gorm:"index" json:"serverId"`
	Level    int    `gorm:"index" json:"level"`
	VIPLevel int    `json:"vipLevel"`
	Power    int64  `json:"power"`
	Status   int8   `json:"status"`
	Account  PlayerAccount `gorm:"foreignKey:UID;references:UID" json:"account,omitempty"`
}

func (PlayerRole) TableName() string { return "player_role" }

type PlayerAssetSnapshot struct {
	BaseModel
	UID     uint64 `gorm:"index" json:"uid"`
	RoleID  uint64 `gorm:"uniqueIndex" json:"roleId"`
	Yuanbao int64  `json:"yuanbao"`
	Gold    int64  `json:"gold"`
}

func (PlayerAssetSnapshot) TableName() string { return "player_asset_snapshot" }

type PlayerGMLog struct {
	BaseModel
	UID     uint64         `gorm:"index" json:"uid"`
	RoleID  uint64         `json:"roleId"`
	AdminID uint64         `gorm:"index" json:"adminId"`
	Action  string         `gorm:"size:64" json:"action"`
	Reason  string         `gorm:"size:255" json:"reason"`
	Detail  string `json:"detail"`
}

func (PlayerGMLog) TableName() string { return "player_gm_log" }
