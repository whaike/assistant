package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// UserController 用户控制器
type UserController struct {
	userService *service.UserService
}

// NewUserController 创建UserController实例
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{
		userService: service.NewUserService(db),
	}
}

// GetFamilies 获取用户家庭列表
// @Summary 获取用户家庭列表
// @Tags 用户
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/user/families [get]
func (ctrl *UserController) GetFamilies(c *gin.Context) {
	// 从上下文获取用户信息（由JWT中间件设置）
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权")
		return
	}

	familyID, exists := c.Get("family_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权")
		return
	}

	// 获取家庭列表
	result, err := ctrl.userService.GetUserFamilies(userID.(uint), familyID.(uint))
	if err != nil {
		logger.Error("获取家庭列表失败",
			zap.Uint("user_id", userID.(uint)),
			zap.Error(err),
		)
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, result)
}

// SwitchFamilyRequest 切换家庭请求
type SwitchFamilyRequest struct {
	FamilyID uint `json:"family_id" binding:"required"`
}

// SwitchFamily 切换家庭
// @Summary 切换家庭
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body SwitchFamilyRequest true "切换家庭请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/user/switch-family [post]
func (ctrl *UserController) SwitchFamily(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权")
		return
	}

	// 解析请求参数
	var req SwitchFamilyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 调用服务层切换家庭
	result, err := ctrl.userService.SwitchFamily(userID.(uint), req.FamilyID)
	if err != nil {
		// 根据错误类型返回不同状态码
		if err.Error() == "您不是该家庭成员" {
			logger.Warn("用户尝试切换到无权限的家庭",
				zap.Uint("user_id", userID.(uint)),
				zap.Uint("target_family_id", req.FamilyID),
			)
			response.Error(c, http.StatusForbidden, err.Error())
			return
		}

		logger.Error("切换家庭失败",
			zap.Uint("user_id", userID.(uint)),
			zap.Uint("target_family_id", req.FamilyID),
			zap.Error(err),
		)
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	logger.Info("用户切换家庭成功",
		zap.Uint("user_id", userID.(uint)),
		zap.Uint("family_id", req.FamilyID),
		zap.String("family_name", result.FamilyName),
		zap.String("role", result.MyRole),
	)

	response.Success(c, result)
}

// GetProfile 获取用户信息（已存在的方法，保留）
func (ctrl *UserController) GetProfile(c *gin.Context) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权")
		return
	}

	userID := userIDStr.(uint)
	response.Success(c, gin.H{
		"user_id": userID,
		"message": "获取用户信息成功",
	})
}

// parseUintParam 解析uint参数
func parseUintParam(c *gin.Context, param string) (uint, error) {
	value, err := strconv.ParseUint(c.Param(param), 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(value), nil
}
