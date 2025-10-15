package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AuthController 认证控制器
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController 创建认证控制器实例
func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{
		authService: service.NewAuthService(db),
	}
}

// Register 用户注册
// @Summary 用户注册
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body service.RegisterRequest true "注册信息"
// @Success 200 {object} response.Response
// @Router /api/v1/auth/register [post]
func (ctrl *AuthController) Register(c *gin.Context) {
	var req service.RegisterRequest

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 调用服务层处理注册
	result, err := ctrl.authService.Register(&req)
	if err != nil {
		logger.Error("注册失败",
			zap.String("phone", req.Phone),
			zap.Error(err),
		)

		// 根据错误类型返回不同的错误码
		errorMsg := err.Error()
		switch errorMsg {
		case "该手机号已被注册":
			response.Error(c, response.CodeUserExists, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("用户注册成功",
		zap.String("phone", req.Phone),
		zap.String("nickname", req.Nickname),
	)

	response.Success(c, result)
}

// Login 用户登录
// @Summary 用户登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body service.LoginRequest true "登录信息"
// @Success 200 {object} response.Response
// @Router /api/v1/auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var req service.LoginRequest

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 调用服务层处理登录
	result, err := ctrl.authService.Login(&req)
	if err != nil {
		logger.Warn("登录失败",
			zap.String("phone", req.Phone),
			zap.Error(err),
		)

		// 根据错误类型返回不同的错误码
		errorMsg := err.Error()
		switch errorMsg {
		case "用户不存在":
			response.Error(c, response.CodeUserNotFound, errorMsg)
		case "密码错误":
			response.Error(c, response.CodePasswordIncorrect, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("用户登录成功", zap.String("phone", req.Phone))

	response.Success(c, result)
}
