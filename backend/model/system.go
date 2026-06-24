package model

import "time"

type SysAdmin struct {
	BaseModel
	Username    string     `gorm:"size:64;uniqueIndex" json:"username"`
	Password    string     `gorm:"size:255" json:"-"`
	Nickname    string     `gorm:"size:64" json:"nickname"`
	Mobile      string     `gorm:"size:32" json:"mobile"`
	Status      int8       `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	Roles       []SysRole  `gorm:"many2many:sys_admin_role;joinForeignKey:AdminID;joinReferences:RoleID" json:"roles,omitempty"`
}

func (SysAdmin) TableName() string { return "sys_admin" }

type SysRole struct {
	BaseModel
	RoleName string    `gorm:"size:64" json:"roleName"`
	RoleCode string    `gorm:"size:64;uniqueIndex" json:"roleCode"`
	Remark   string    `gorm:"size:255" json:"remark"`
	Status   int8      `json:"status"`
	Menus    []SysMenu `gorm:"many2many:sys_role_menu;joinForeignKey:RoleID;joinReferences:MenuID" json:"menus,omitempty"`
}

func (SysRole) TableName() string { return "sys_role" }

type SysAdminRole struct {
	BaseModel
	AdminID uint64 `json:"adminId"`
	RoleID  uint64 `json:"roleId"`
}

func (SysAdminRole) TableName() string { return "sys_admin_role" }

type SysMenu struct {
	BaseModel
	ParentID   uint64    `json:"parentId"`
	Name       string    `gorm:"size:64" json:"name"`
	Path       string    `gorm:"size:128" json:"path"`
	Component  string    `gorm:"size:128" json:"component"`
	Icon       string    `gorm:"size:64" json:"icon"`
	Permission string    `gorm:"size:128;index" json:"permission"`
	Type       int8      `json:"type"`
	Sort       int       `json:"sort"`
	Visible    int8      `json:"visible"`
	Status     int8      `json:"status"`
	Children   []SysMenu `gorm:"-" json:"children,omitempty"`
}

func (SysMenu) TableName() string { return "sys_menu" }

type SysRoleMenu struct {
	BaseModel
	RoleID uint64 `json:"roleId"`
	MenuID uint64 `json:"menuId"`
}

func (SysRoleMenu) TableName() string { return "sys_role_menu" }

type SysLoginLog struct {
	BaseModel
	AdminID   uint64 `json:"adminId"`
	Username  string `gorm:"size:64" json:"username"`
	IP        string `gorm:"size:64" json:"ip"`
	UserAgent string `gorm:"size:255" json:"userAgent"`
	Status    int8   `json:"status"`
	Message   string `gorm:"size:255" json:"message"`
}

func (SysLoginLog) TableName() string { return "sys_login_log" }

type SysOperationLog struct {
	BaseModel
	AdminID     uint64 `json:"adminId"`
	Username    string `gorm:"size:64" json:"username"`
	Module      string `gorm:"size:64" json:"module"`
	Action      string `gorm:"size:64" json:"action"`
	RequestURI  string `gorm:"size:255" json:"requestUri"`
	RequestBody string `json:"requestBody"`
	IP          string `gorm:"size:64" json:"ip"`
	Result      int8   `json:"result"`
}

func (SysOperationLog) TableName() string { return "sys_operation_log" }
