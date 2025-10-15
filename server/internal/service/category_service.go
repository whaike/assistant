package service

import (
	"fmt"
	"time"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// CategoryResponse 分类响应
type CategoryResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	Type      string    `json:"type"`
	IsSystem  bool      `json:"is_system"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

// ListCategoryResponse 分类列表响应
type ListCategoryResponse struct {
	Income  []CategoryResponse `json:"income"`
	Expense []CategoryResponse `json:"expense"`
}

// CategoryService 分类服务
type CategoryService struct {
	categoryDAO *dao.CategoryDAO
}

// NewCategoryService 创建分类服务实例
func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{
		categoryDAO: dao.NewCategoryDAO(db),
	}
}

// ListCategories 获取所有分类（按类型分组）
func (s *CategoryService) ListCategories() (*ListCategoryResponse, error) {
	// 获取所有分类
	categories, err := s.categoryDAO.ListCategories()
	if err != nil {
		return nil, fmt.Errorf("获取分类列表失败: %w", err)
	}

	// 按类型分组
	income := make([]CategoryResponse, 0)
	expense := make([]CategoryResponse, 0)

	for _, cat := range categories {
		resp := CategoryResponse{
			ID:        cat.ID,
			Name:      cat.Name,
			Icon:      cat.Icon,
			Type:      string(cat.Type),
			IsSystem:  cat.IsSystem,
			SortOrder: cat.SortOrder,
			CreatedAt: cat.CreatedAt,
		}

		if cat.Type == model.TypeIncome {
			income = append(income, resp)
		} else {
			expense = append(expense, resp)
		}
	}

	return &ListCategoryResponse{
		Income:  income,
		Expense: expense,
	}, nil
}

// GetCategoriesByType 按类型获取分类
func (s *CategoryService) GetCategoriesByType(categoryType string) ([]CategoryResponse, error) {
	// 验证类型
	var transactionType model.TransactionType
	if categoryType == "income" {
		transactionType = model.TypeIncome
	} else if categoryType == "expense" {
		transactionType = model.TypeExpense
	} else {
		return nil, fmt.Errorf("无效的分类类型")
	}

	// 获取分类
	categories, err := s.categoryDAO.GetCategoriesByType(transactionType)
	if err != nil {
		return nil, fmt.Errorf("获取分类列表失败: %w", err)
	}

	// 转换为响应格式
	list := make([]CategoryResponse, 0, len(categories))
	for _, cat := range categories {
		list = append(list, CategoryResponse{
			ID:        cat.ID,
			Name:      cat.Name,
			Icon:      cat.Icon,
			Type:      string(cat.Type),
			IsSystem:  cat.IsSystem,
			SortOrder: cat.SortOrder,
			CreatedAt: cat.CreatedAt,
		})
	}

	return list, nil
}
