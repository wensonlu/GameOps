package service

import (
	"errors"

	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"

	"gorm.io/gorm"
)

type SystemService struct{}

func NewSystemService() *SystemService { return &SystemService{} }

type AdminSaveRequest struct {
	ID       uint64   `json:"id"`
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password"`
	Nickname string   `json:"nickname"`
	Mobile   string   `json:"mobile"`
	Status   int8     `json:"status"`
	RoleIDs  []uint64 `json:"roleIds"`
}

type RoleSaveRequest struct {
	ID       uint64   `json:"id"`
	RoleName string   `json:"roleName" binding:"required"`
	RoleCode string   `json:"roleCode" binding:"required"`
	Remark   string   `json:"remark"`
	Status   int8     `json:"status"`
	MenuIDs  []uint64 `json:"menuIds"`
}

type MenuSaveRequest struct {
	ID         uint64 `json:"id"`
	ParentID   uint64 `json:"parentId"`
	Name       string `json:"name" binding:"required"`
	Path       string `json:"path"`
	Component  string `json:"component"`
	Icon       string `json:"icon"`
	Permission string `json:"permission"`
	Type       int8   `json:"type"`
	Sort       int    `json:"sort"`
	Visible    int8   `json:"visible"`
	Status     int8   `json:"status"`
}

func (s *SystemService) ListAdmins(pageNum, pageSize int, username string) ([]model.SysAdmin, int64, error) {
	db := global.DB.Model(&model.SysAdmin{})
	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.SysAdmin
	if err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	for i := range list {
		var roles []model.SysRole
		_ = global.DB.Table("sys_role r").
			Select("r.*").
			Joins("JOIN sys_admin_role ar ON ar.role_id = r.id AND ar.deleted_at IS NULL").
			Where("ar.admin_id = ? AND r.deleted_at IS NULL", list[i].ID).
			Scan(&roles).Error
		list[i].Roles = roles
	}
	return list, total, nil
}

func (s *SystemService) CreateOrUpdateAdmin(req AdminSaveRequest, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	return global.DB.Transaction(func(tx *gorm.DB) error {
		admin := model.SysAdmin{
			Username:  req.Username,
			Nickname:  req.Nickname,
			Mobile:    req.Mobile,
			Status:    req.Status,
			BaseModel: model.BaseModel{Operator: operator},
		}
		if req.ID == 0 {
			if req.Password == "" {
				req.Password = "123456"
			}
			hash, err := utils.HashPassword(req.Password)
			if err != nil {
				return err
			}
			admin.Password = hash
			if err := tx.Create(&admin).Error; err != nil {
				return err
			}
		} else {
			admin.ID = req.ID
			updates := map[string]interface{}{
				"nickname": req.Nickname,
				"mobile":   req.Mobile,
				"status":   req.Status,
				"operator": operator,
			}
			if req.Password != "" {
				hash, err := utils.HashPassword(req.Password)
				if err != nil {
					return err
				}
				updates["password"] = hash
			}
			if err := tx.Model(&model.SysAdmin{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
				return err
			}
			admin.ID = req.ID
		}
		if req.RoleIDs != nil {
			if err := tx.Unscoped().Where("admin_id = ?", admin.ID).Delete(&model.SysAdminRole{}).Error; err != nil {
				return err
			}
			for _, roleID := range req.RoleIDs {
				if err := tx.Create(&model.SysAdminRole{AdminID: admin.ID, RoleID: roleID, BaseModel: model.BaseModel{Operator: operator}}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *SystemService) ResetPassword(adminID uint64, password, operator string) error {
	if adminID == 0 || password == "" {
		return errors.New("参数错误")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	return global.DB.Model(&model.SysAdmin{}).Where("id = ?", adminID).Updates(map[string]interface{}{
		"password": hash,
		"operator": operator,
	}).Error
}

func (s *SystemService) ListRoles(pageNum, pageSize int, keyword string) ([]model.SysRole, int64, error) {
	db := global.DB.Model(&model.SysRole{})
	if keyword != "" {
		db = db.Where("role_name LIKE ? OR role_code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.SysRole
	if err := db.Order("id desc").Limit(pageSize).Offset(utils.Offset(pageNum, pageSize)).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	for i := range list {
		var menus []model.SysMenu
		_ = global.DB.Table("sys_menu m").
			Select("m.*").
			Joins("JOIN sys_role_menu rm ON rm.menu_id = m.id AND rm.deleted_at IS NULL").
			Where("rm.role_id = ? AND m.deleted_at IS NULL", list[i].ID).
			Scan(&menus).Error
		list[i].Menus = menus
	}
	return list, total, nil
}

func (s *SystemService) CreateOrUpdateRole(req RoleSaveRequest, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	return global.DB.Transaction(func(tx *gorm.DB) error {
		role := model.SysRole{
			RoleName:  req.RoleName,
			RoleCode:  req.RoleCode,
			Remark:    req.Remark,
			Status:    req.Status,
			BaseModel: model.BaseModel{Operator: operator},
		}
		if req.ID == 0 {
			if err := tx.Create(&role).Error; err != nil {
				return err
			}
		} else {
			role.ID = req.ID
			if err := tx.Model(&model.SysRole{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"role_name": req.RoleName,
				"role_code": req.RoleCode,
				"remark":    req.Remark,
				"status":    req.Status,
				"operator":  operator,
			}).Error; err != nil {
				return err
			}
		}
		if req.MenuIDs != nil {
			if err := tx.Unscoped().Where("role_id = ?", role.ID).Delete(&model.SysRoleMenu{}).Error; err != nil {
				return err
			}
			for _, menuID := range req.MenuIDs {
				if err := tx.Create(&model.SysRoleMenu{RoleID: role.ID, MenuID: menuID, BaseModel: model.BaseModel{Operator: operator}}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *SystemService) ListMenus() ([]model.SysMenu, error) {
	var menus []model.SysMenu
	err := global.DB.Order("sort asc,id asc").Find(&menus).Error
	return buildMenuTree(menus, 0), err
}

func (s *SystemService) CreateOrUpdateMenu(req MenuSaveRequest, operator string) error {
	if req.Status == 0 {
		req.Status = 1
	}
	if req.Visible == 0 {
		req.Visible = 1
	}
	menu := model.SysMenu{
		ParentID:   req.ParentID,
		Name:       req.Name,
		Path:       req.Path,
		Component:  req.Component,
		Icon:       req.Icon,
		Permission: req.Permission,
		Type:       req.Type,
		Sort:       req.Sort,
		Visible:    req.Visible,
		Status:     req.Status,
		BaseModel:  model.BaseModel{Operator: operator},
	}
	if req.ID == 0 {
		return global.DB.Create(&menu).Error
	}
	return global.DB.Model(&model.SysMenu{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"parent_id":   req.ParentID,
		"name":        req.Name,
		"path":        req.Path,
		"component":   req.Component,
		"icon":        req.Icon,
		"permission":  req.Permission,
		"type":        req.Type,
		"sort":        req.Sort,
		"visible":     req.Visible,
		"status":      req.Status,
		"operator":    operator,
	}).Error
}

func buildMenuTree(menus []model.SysMenu, parentID uint64) []model.SysMenu {
	result := make([]model.SysMenu, 0)
	for _, menu := range menus {
		if menu.ParentID == parentID {
			menu.Children = buildMenuTree(menus, menu.ID)
			result = append(result, menu)
		}
	}
	return result
}
