package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	jwtpkg "github.com/whaike/life-assistant/internal/pkg/jwt"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"go.uber.org/zap"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头获取Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Warn("请求头缺少Authorization")
			response.Error(c, response.CodeUnauthorized, "请先登录")
			c.Abort()
			return
		}

		// 2. 检查Token格式 (Bearer xxx)
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Warn("Token格式错误", zap.String("auth_header", authHeader))
			response.Error(c, response.CodeUnauthorized, "Token格式错误")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. 解析和验证Token
		claims, err := jwtpkg.ParseToken(tokenString)
		if err != nil {
			logger.Warn("Token验证失败", zap.Error(err))

			// 根据错误类型返回不同的错误码
			if err == jwtpkg.ErrTokenExpired {
				response.Error(c, response.CodeTokenExpired, "Token已过期，请重新登录")
			} else {
				response.Error(c, response.CodeTokenInvalid, "Token无效")
			}
			c.Abort()
			return
		}

		// 4. 将用户信息存入Context
		c.Set("user_id", claims.UserID)
		c.Set("family_id", claims.FamilyID)
		c.Set("role", claims.Role)

		// 5. 继续处理请求
		c.Next()
	}
}

// GetUserID 从Context获取用户ID
func GetUserID(c *gin.Context) uint {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	return userID.(uint)
}

// GetFamilyID 从Context获取家庭ID
func GetFamilyID(c *gin.Context) uint {
	familyID, exists := c.Get("family_id")
	if !exists {
		return 0
	}
	return familyID.(uint)
}

// GetRole 从Context获取角色
func GetRole(c *gin.Context) string {
	role, exists := c.Get("role")
	if !exists {
		return ""
	}
	return role.(string)
}
