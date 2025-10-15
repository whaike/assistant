package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/middleware"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// FamilyController 家庭控制器
type FamilyController struct {
	familyService *service.FamilyService
}

// NewFamilyController 创建家庭控制器实例
func NewFamilyController(db *gorm.DB) *FamilyController {
	return &FamilyController{
		familyService: service.NewFamilyService(db),
	}
}

// Get 获取家庭信息
func (ctrl *FamilyController) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	result, err := ctrl.familyService.GetFamily(userID, familyID)
	if err != nil {
		logger.Error("获取家庭信息失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "家庭不存在":
			response.Error(c, response.CodeFamilyNotFound, errorMsg)
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	response.Success(c, result)
}

// Update 更新家庭信息
func (ctrl *FamilyController) Update(c *gin.Context) {
	var req service.UpdateFamilyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	err := ctrl.familyService.UpdateFamily(userID, familyID, &req)
	if err != nil {
		logger.Error("更新家庭信息失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "只有家庭创建者可以修改家庭信息":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("更新家庭信息成功",
		zap.Uint("user_id", userID),
		zap.String("name", req.Name),
	)

	response.Success(c, gin.H{"message": "更新成功"})
}

// GetMembers 获取家庭成员列表
func (ctrl *FamilyController) GetMembers(c *gin.Context) {
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	result, err := ctrl.familyService.GetMembers(userID, familyID)
	if err != nil {
		logger.Error("获取成员列表失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "权限不足，无法查看成员列表":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	response.Success(c, result)
}

// GenerateInvite 生成邀请码
func (ctrl *FamilyController) GenerateInvite(c *gin.Context) {
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	inviteCode, err := ctrl.familyService.GenerateInviteCode(userID, familyID)
	if err != nil {
		logger.Error("生成邀请码失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "只有家庭创建者可以生成邀请码":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("生成邀请码成功",
		zap.Uint("user_id", userID),
		zap.String("invite_code", inviteCode),
	)

	response.Success(c, gin.H{
		"invite_code": inviteCode,
		"expires_at":  nil,
	})
}

// Join 加入家庭
func (ctrl *FamilyController) Join(c *gin.Context) {
	var req service.InviteMemberRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	userID := middleware.GetUserID(c)

	familyID, err := ctrl.familyService.JoinFamily(userID, &req)
	if err != nil {
		logger.Error("加入家庭失败",
			zap.Uint("user_id", userID),
			zap.String("invite_code", req.InviteCode),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "邀请码无效":
			response.Error(c, response.CodeInvalidParams, errorMsg)
		case "您已经是该家庭成员":
			response.Error(c, response.CodeRecordExists, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("加入家庭成功",
		zap.Uint("user_id", userID),
		zap.Uint("family_id", familyID),
	)

	response.Success(c, gin.H{
		"message":   "加入家庭成功",
		"family_id": familyID,
	})
}

// RemoveMember 移除成员
func (ctrl *FamilyController) RemoveMember(c *gin.Context) {
	targetUserID, err := strconv.ParseUint(c.Param("user_id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "用户ID格式错误")
		return
	}

	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	err = ctrl.familyService.RemoveMember(userID, familyID, uint(targetUserID))
	if err != nil {
		logger.Error("移除成员失败",
			zap.Uint("operator_id", userID),
			zap.Uint("target_user_id", uint(targetUserID)),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "只有家庭创建者可以移除成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "目标用户不是该家庭成员":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "不能移除自己":
			response.Error(c, response.CodeInvalidOperation, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("移除成员成功",
		zap.Uint("operator_id", userID),
		zap.Uint("target_user_id", uint(targetUserID)),
	)

	response.Success(c, gin.H{"message": "移除成功"})
}

// UpdateRole 更新成员角色
func (ctrl *FamilyController) UpdateRole(c *gin.Context) {
	var req service.UpdateMemberRoleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	err := ctrl.familyService.UpdateMemberRole(userID, familyID, &req)
	if err != nil {
		logger.Error("更新成员角色失败",
			zap.Uint("operator_id", userID),
			zap.Uint("target_user_id", req.UserID),
			zap.String("role", req.Role),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "不是该家庭成员":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "只有家庭创建者可以修改成员角色":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "目标用户不是该家庭成员":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "不能修改自己的角色":
			response.Error(c, response.CodeInvalidOperation, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("更新成员角色成功",
		zap.Uint("operator_id", userID),
		zap.Uint("target_user_id", req.UserID),
		zap.String("role", req.Role),
	)

	response.Success(c, gin.H{"message": "更新成功"})
}
