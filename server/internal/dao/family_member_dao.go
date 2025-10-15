package dao

import (
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// FamilyInfo 家庭信息结构
type FamilyInfo struct {
	FamilyID    uint   `json:"family_id"`
	FamilyName  string `json:"family_name"`
	Role        string `json:"role"`
	MemberCount int64  `json:"member_count"`
}

// FamilyMemberDAO 家庭成员数据访问对象
type FamilyMemberDAO struct {
	*BaseDAO
}

// NewFamilyMemberDAO 创建FamilyMemberDAO实例
func NewFamilyMemberDAO(db *gorm.DB) *FamilyMemberDAO {
	return &FamilyMemberDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// CreateMember 添加家庭成员
func (dao *FamilyMemberDAO) CreateMember(member *model.FamilyMember) error {
	return dao.DB.Create(member).Error
}

// GetMemberByUserAndFamily 获取用户在指定家庭的成员信息
func (dao *FamilyMemberDAO) GetMemberByUserAndFamily(userID, familyID uint) (*model.FamilyMember, error) {
	var member model.FamilyMember
	err := dao.DB.Where("user_id = ? AND family_id = ?", userID, familyID).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetFamiliesByUser 获取用户的所有家庭
func (dao *FamilyMemberDAO) GetFamiliesByUser(userID uint) ([]model.FamilyMember, error) {
	var members []model.FamilyMember
	err := dao.DB.Where("user_id = ?", userID).Preload("Family").Find(&members).Error
	if err != nil {
		return nil, err
	}
	return members, nil
}

// GetMembersByFamily 获取家庭的所有成员
func (dao *FamilyMemberDAO) GetMembersByFamily(familyID uint) ([]model.FamilyMember, error) {
	var members []model.FamilyMember
	err := dao.DB.Where("family_id = ?", familyID).Preload("User").Find(&members).Error
	if err != nil {
		return nil, err
	}
	return members, nil
}

// IsMember 检查是否为家庭成员
func (dao *FamilyMemberDAO) IsMember(userID, familyID uint) (bool, error) {
	var count int64
	err := dao.DB.Model(&model.FamilyMember{}).
		Where("user_id = ? AND family_id = ?", userID, familyID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetMemberRole 获取成员角色
func (dao *FamilyMemberDAO) GetMemberRole(userID, familyID uint) (model.FamilyRole, error) {
	var member model.FamilyMember
	err := dao.DB.Where("user_id = ? AND family_id = ?", userID, familyID).
		First(&member).Error
	if err != nil {
		return "", err
	}
	return member.Role, nil
}

// UpdateMemberRole 更新成员角色
func (dao *FamilyMemberDAO) UpdateMemberRole(userID, familyID uint, role model.FamilyRole) error {
	return dao.DB.Model(&model.FamilyMember{}).
		Where("user_id = ? AND family_id = ?", userID, familyID).
		Update("role", role).Error
}

// RemoveMember 移除成员
func (dao *FamilyMemberDAO) RemoveMember(userID, familyID uint) error {
	return dao.DB.Where("user_id = ? AND family_id = ?", userID, familyID).
		Delete(&model.FamilyMember{}).Error
}

// CountMembers 统计家庭成员数
func (dao *FamilyMemberDAO) CountMembers(familyID uint) (int64, error) {
	var count int64
	err := dao.DB.Model(&model.FamilyMember{}).
		Where("family_id = ?", familyID).
		Count(&count).Error
	return count, err
}

// GetFamilyInfoByUserID 获取用户在指定家庭的详细信息
func (dao *FamilyMemberDAO) GetFamilyInfoByUserID(userID, familyID uint) (*FamilyInfo, error) {
	var member model.FamilyMember
	err := dao.DB.Where("user_id = ? AND family_id = ?", userID, familyID).
		Preload("Family").
		First(&member).Error
	if err != nil {
		return nil, err
	}

	// 统计成员数
	memberCount, err := dao.CountMembers(familyID)
	if err != nil {
		return nil, err
	}

	return &FamilyInfo{
		FamilyID:    member.FamilyID,
		FamilyName:  member.Family.Name,
		Role:        string(member.Role),
		MemberCount: memberCount,
	}, nil
}
