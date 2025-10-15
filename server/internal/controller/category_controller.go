package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CategoryController 分类控制器
type CategoryController struct {
	categoryService *service.CategoryService
}

// NewCategoryController 创建分类控制器实例
func NewCategoryController(db *gorm.DB) *CategoryController {
	return &CategoryController{
		categoryService: service.NewCategoryService(db),
	}
}

// List 获取分类列表
func (ctrl *CategoryController) List(c *gin.Context) {
	// 调用服务层获取分类列表
	result, err := ctrl.categoryService.ListCategories()
	if err != nil {
		logger.Error("获取分类列表失败", zap.Error(err))
		response.Error(c, response.CodeInternalError, "获取分类列表失败")
		return
	}

	response.Success(c, result)
}
