package middleware

import (
	"gameops/backend/global"
	"gameops/backend/model"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

func ButtonPermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		adminID := AdminID(c)
		if adminID == 1 {
			c.Next()
			return
		}
		var count int64
		err := global.DB.Table("sys_admin_role ar").
			Joins("JOIN sys_role_menu rm ON rm.role_id = ar.role_id AND rm.deleted_at IS NULL").
			Joins("JOIN sys_menu m ON m.id = rm.menu_id AND m.deleted_at IS NULL").
			Where("ar.admin_id = ? AND ar.deleted_at IS NULL AND m.permission = ? AND m.status = ?", adminID, permission, 1).
			Count(&count).Error
		if err != nil || count == 0 {
			utils.Abort(c, 403, "permission denied")
			return
		}
		c.Next()
	}
}

func LoadPermissions(adminID uint64) ([]string, error) {
	if adminID == 1 {
		var menus []model.SysMenu
		if err := global.DB.Where("status = ?", 1).Find(&menus).Error; err != nil {
			return nil, err
		}
		result := make([]string, 0, len(menus))
		for _, menu := range menus {
			if menu.Permission != "" {
				result = append(result, menu.Permission)
			}
		}
		return result, nil
	}
	var permissions []string
	err := global.DB.Table("sys_admin_role ar").
		Select("m.permission").
		Joins("JOIN sys_role_menu rm ON rm.role_id = ar.role_id AND rm.deleted_at IS NULL").
		Joins("JOIN sys_menu m ON m.id = rm.menu_id AND m.deleted_at IS NULL").
		Where("ar.admin_id = ? AND ar.deleted_at IS NULL AND m.status = ? AND m.permission <> ''", adminID, 1).
		Pluck("m.permission", &permissions).Error
	return permissions, err
}
