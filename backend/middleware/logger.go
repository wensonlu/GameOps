package middleware

import (
	"bytes"
	"io"
	"strings"

	"gameops/backend/global"
	"gameops/backend/model"

	"github.com/gin-gonic/gin"
)

func OperationLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		var bodyBytes []byte
		if c.Request.Body != nil && c.Request.ContentLength > 0 {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
		c.Next()
		if c.Request.Method == "GET" || strings.HasPrefix(c.FullPath(), "/api/auth") {
			return
		}
		adminID := AdminID(c)
		username := Username(c)
		body := string(bodyBytes)
		if len(body) > 1000 {
			body = body[:1000]
		}
		logRow := model.SysOperationLog{
			AdminID:     adminID,
			Username:    username,
			Module:      moduleName(c.FullPath()),
			Action:      c.Request.Method,
			RequestURI:  c.Request.RequestURI,
			RequestBody: body,
			IP:          c.ClientIP(),
			Result:      1,
			BaseModel:   model.BaseModel{Operator: username},
		}
		if len(c.Errors) > 0 {
			logRow.Result = 2
		}
		_ = global.DB.Create(&logRow).Error
	}
}

func moduleName(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return "unknown"
}
