package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/pkg/response"
)

// RequireOwner 要求Owner角色
func RequireOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRole(c)
		if role != "owner" {
			response.Error(c, response.CodePermissionDenied, "需要家庭创建者权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAdultOrOwner 要求Adult或Owner角色
func RequireAdultOrOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRole(c)
		if role != "owner" && role != "adult" {
			response.Error(c, response.CodePermissionDenied, "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}
