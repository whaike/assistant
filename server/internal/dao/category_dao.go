package dao

import (
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// CategoryDAO 分类数据访问对象
type CategoryDAO struct {
	*BaseDAO
}

// NewCategoryDAO 创建CategoryDAO实例
func NewCategoryDAO(db *gorm.DB) *CategoryDAO {
	return &CategoryDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// GetCategoryByID 根据ID获取分类
func (dao *CategoryDAO) GetCategoryByID(id uint) (*model.Category, error) {
	var category model.Category
	err := dao.DB.Where("id = ?", id).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// ListCategories 获取所有分类列表
func (dao *CategoryDAO) ListCategories() ([]model.Category, error) {
	var categories []model.Category
	err := dao.DB.Order("type ASC, sort_order ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}

// GetCategoriesByType 按类型获取分类
func (dao *CategoryDAO) GetCategoriesByType(categoryType model.TransactionType) ([]model.Category, error) {
	var categories []model.Category
	err := dao.DB.Where("type = ?", categoryType).
		Order("sort_order ASC").
		Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}
