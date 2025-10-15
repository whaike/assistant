package dao

import (
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// UserDAO 用户数据访问对象
type UserDAO struct {
	*BaseDAO
}

// NewUserDAO 创建UserDAO实例
func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// CreateUser 创建用户
func (dao *UserDAO) CreateUser(user *model.User) error {
	return dao.DB.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (dao *UserDAO) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	err := dao.DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByPhone 根据手机号获取用户
func (dao *UserDAO) GetUserByPhone(phone string) (*model.User, error) {
	var user model.User
	err := dao.DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (dao *UserDAO) UpdateUser(user *model.User) error {
	return dao.DB.Save(user).Error
}

// UserExists 检查用户是否存在
func (dao *UserDAO) UserExists(phone string) (bool, error) {
	var count int64
	err := dao.DB.Model(&model.User{}).Where("phone = ?", phone).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
