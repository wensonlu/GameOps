package middleware

import (
	"log"
	"runtime/debug"

	"gameops/backend/utils"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic: %v\n%s", err, string(debug.Stack()))
				utils.Abort(c, 500, "server error")
			}
		}()
		c.Next()
	}
}
