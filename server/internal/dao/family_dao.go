package dao

import (
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// FamilyDAO 家庭数据访问对象
type FamilyDAO struct {
	*BaseDAO
}

// NewFamilyDAO 创建FamilyDAO实例
func NewFamilyDAO(db *gorm.DB) *FamilyDAO {
	return &FamilyDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// CreateFamily 创建家庭
func (dao *FamilyDAO) CreateFamily(family *model.Family) error {
	return dao.DB.Create(family).Error
}

// GetFamilyByID 根据ID获取家庭
func (dao *FamilyDAO) GetFamilyByID(id uint) (*model.Family, error) {
	var family model.Family
	err := dao.DB.Where("id = ?", id).First(&family).Error
	if err != nil {
		return nil, err
	}
	return &family, nil
}

// UpdateFamily 更新家庭信息
func (dao *FamilyDAO) UpdateFamily(family *model.Family) error {
	return dao.DB.Save(family).Error
}

// GetFamilyByInviteCode 根据邀请码获取家庭
func (dao *FamilyDAO) GetFamilyByInviteCode(inviteCode string) (*model.Family, error) {
	var family model.Family
	err := dao.DB.Where("invite_code = ?", inviteCode).First(&family).Error
	if err != nil {
		return nil, err
	}
	return &family, nil
}

// UpdateInviteCode 更新邀请码
func (dao *FamilyDAO) UpdateInviteCode(familyID uint, inviteCode string) error {
	return dao.DB.Model(&model.Family{}).
		Where("id = ?", familyID).
		Update("invite_code", inviteCode).Error
}
