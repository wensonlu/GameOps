package middleware

import (
	"strings"

	"gameops/backend/global"
	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			utils.Abort(c, 401, "missing token")
			return
		}
		tokenString := strings.TrimPrefix(header, "Bearer ")
		claims, err := utils.ParseToken(global.Config.JWT.Secret, tokenString)
		if err != nil {
			utils.Abort(c, 401, "invalid token")
			return
		}
		c.Set("adminId", claims.AdminID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

func AdminID(c *gin.Context) uint64 {
	value, exists := c.Get("adminId")
	if !exists {
		return 0
	}
	id, _ := value.(uint64)
	return id
}

func Username(c *gin.Context) string {
	value, exists := c.Get("username")
	if !exists {
		return ""
	}
	name, _ := value.(string)
	return name
}
