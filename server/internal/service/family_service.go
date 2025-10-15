package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/util"
	"gorm.io/gorm"
)

// GetFamilyResponse 家庭信息响应
type GetFamilyResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	InviteCode  string    `json:"invite_code"`
	MemberCount int64     `json:"member_count"`
	MyRole      string    `json:"my_role"`
	CreatedAt   time.Time `json:"created_at"`
}

// UpdateFamilyRequest 更新家庭请求
type UpdateFamilyRequest struct {
	Name string `json:"name" binding:"required"`
}

// MemberResponse 成员响应
type MemberResponse struct {
	UserID   uint      `json:"user_id"`
	Nickname string    `json:"nickname"`
	Avatar   string    `json:"avatar"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// InviteMemberRequest 邀请成员请求
type InviteMemberRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
	Role       string `json:"role" binding:"omitempty,oneof=adult child"`
}

// UpdateMemberRoleRequest 更新成员角色请求
type UpdateMemberRoleRequest struct {
	UserID uint   `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required,oneof=owner adult child"`
}

// FamilyService 家庭服务
type FamilyService struct {
	familyDAO       *dao.FamilyDAO
	familyMemberDAO *dao.FamilyMemberDAO
	userDAO         *dao.UserDAO
}

// NewFamilyService 创建家庭服务实例
func NewFamilyService(db *gorm.DB) *FamilyService {
	return &FamilyService{
		familyDAO:       dao.NewFamilyDAO(db),
		familyMemberDAO: dao.NewFamilyMemberDAO(db),
		userDAO:         dao.NewUserDAO(db),
	}
}

// GetFamily 获取家庭信息
func (s *FamilyService) GetFamily(userID, familyID uint) (*GetFamilyResponse, error) {
	// 1. 验证用户是否为家庭成员
	isMember, err := s.familyMemberDAO.IsMember(userID, familyID)
	if err != nil {
		return nil, fmt.Errorf("检查成员关系失败: %w", err)
	}
	if !isMember {
		return nil, errors.New("不是该家庭成员")
	}

	// 2. 获取家庭信息
	family, err := s.familyDAO.GetFamilyByID(familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("家庭不存在")
		}
		return nil, fmt.Errorf("获取家庭信息失败: %w", err)
	}

	// 3. 获取成员角色
	role, err := s.familyMemberDAO.GetMemberRole(userID, familyID)
	if err != nil {
		return nil, fmt.Errorf("获取角色失败: %w", err)
	}

	// 4. 统计成员数
	memberCount, err := s.familyMemberDAO.CountMembers(familyID)
	if err != nil {
		return nil, fmt.Errorf("统计成员数失败: %w", err)
	}

	return &GetFamilyResponse{
		ID:          family.ID,
		Name:        family.Name,
		InviteCode:  family.InviteCode,
		MemberCount: memberCount,
		MyRole:      string(role),
		CreatedAt:   family.CreatedAt,
	}, nil
}

// UpdateFamily 更新家庭信息（仅Owner）
func (s *FamilyService) UpdateFamily(userID, familyID uint, req *UpdateFamilyRequest) error {
	// 1. 验证用户角色
	role, err := s.familyMemberDAO.GetMemberRole(userID, familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("不是该家庭成员")
		}
		return fmt.Errorf("获取角色失败: %w", err)
	}

	if role != model.RoleOwner {
		return errors.New("只有家庭创建者可以修改家庭信息")
	}

	// 2. 获取家庭信息
	family, err := s.familyDAO.GetFamilyByID(familyID)
	if err != nil {
		return fmt.Errorf("获取家庭信息失败: %w", err)
	}

	// 3. 更新名称
	family.Name = req.Name

	// 4. 保存更新
	if err := s.familyDAO.UpdateFamily(family); err != nil {
		return fmt.Errorf("更新家庭信息失败: %w", err)
	}

	return nil
}

// GetMembers 获取家庭成员列表
func (s *FamilyService) GetMembers(userID, familyID uint) ([]MemberResponse, error) {
	// 1. 验证用户角色
	role, err := s.familyMemberDAO.GetMemberRole(userID, familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("不是该家庭成员")
		}
		return nil, fmt.Errorf("获取角色失败: %w", err)
	}

	// 2. Child角色不能查看成员列表
	if role == model.RoleChild {
		return nil, errors.New("权限不足，无法查看成员列表")
	}

	// 3. 获取成员列表
	members, err := s.familyMemberDAO.GetMembersByFamily(familyID)
	if err != nil {
		return nil, fmt.Errorf("获取成员列表失败: %w", err)
	}

	// 4. 转换为响应格式
	responses := make([]MemberResponse, 0, len(members))
	for _, member := range members {
		responses = append(responses, MemberResponse{
			UserID:   member.UserID,
			Nickname: member.User.Nickname,
			Avatar:   member.User.Avatar,
			Role:     string(member.Role),
			JoinedAt: member.JoinedAt,
		})
	}

	return responses, nil
}

// GenerateInviteCode 生成邀请码（仅Owner）
func (s *FamilyService) GenerateInviteCode(userID, familyID uint) (string, error) {
	// 1. 验证用户角色
	role, err := s.familyMemberDAO.GetMemberRole(userID, familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("不是该家庭成员")
		}
		return "", fmt.Errorf("获取角色失败: %w", err)
	}

	if role != model.RoleOwner {
		return "", errors.New("只有家庭创建者可以生成邀请码")
	}

	// 2. 生成新的邀请码
	inviteCode := util.GenerateInviteCode()

	// 3. 更新邀请码
	if err := s.familyDAO.UpdateInviteCode(familyID, inviteCode); err != nil {
		return "", fmt.Errorf("更新邀请码失败: %w", err)
	}

	return inviteCode, nil
}

// JoinFamily 加入家庭
func (s *FamilyService) JoinFamily(userID uint, req *InviteMemberRequest) (uint, error) {
	// 1. 根据邀请码查询家庭
	family, err := s.familyDAO.GetFamilyByInviteCode(req.InviteCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.New("邀请码无效")
		}
		return 0, fmt.Errorf("查询家庭失败: %w", err)
	}

	// 2. 检查用户是否已在该家庭
	isMember, err := s.familyMemberDAO.IsMember(userID, family.ID)
	if err != nil {
		return 0, fmt.Errorf("检查成员关系失败: %w", err)
	}
	if isMember {
		return 0, errors.New("您已经是该家庭成员")
	}

	// 3. 确定角色（默认为adult）
	role := model.RoleAdult
	if req.Role != "" {
		role = model.FamilyRole(req.Role)
	}

	// 4. 添加成员
	member := &model.FamilyMember{
		FamilyID: family.ID,
		UserID:   userID,
		Role:     role,
		JoinedAt: time.Now(),
	}

	if err := s.familyMemberDAO.CreateMember(member); err != nil {
		return 0, fmt.Errorf("添加家庭成员失败: %w", err)
	}

	return family.ID, nil
}

// RemoveMember 移除家庭成员（仅Owner）
func (s *FamilyService) RemoveMember(operatorID, familyID, targetUserID uint) error {
	// 1. 验证操作者角色
	role, err := s.familyMemberDAO.GetMemberRole(operatorID, familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("不是该家庭成员")
		}
		return fmt.Errorf("获取角色失败: %w", err)
	}

	if role != model.RoleOwner {
		return errors.New("只有家庭创建者可以移除成员")
	}

	// 2. 检查目标用户是否为成员
	isMember, err := s.familyMemberDAO.IsMember(targetUserID, familyID)
	if err != nil {
		return fmt.Errorf("检查成员关系失败: %w", err)
	}
	if !isMember {
		return errors.New("目标用户不是该家庭成员")
	}

	// 3. 不能移除自己
	if operatorID == targetUserID {
		return errors.New("不能移除自己")
	}

	// 4. 移除成员
	if err := s.familyMemberDAO.RemoveMember(targetUserID, familyID); err != nil {
		return fmt.Errorf("移除成员失败: %w", err)
	}

	return nil
}

// UpdateMemberRole 更新成员角色（仅Owner）
func (s *FamilyService) UpdateMemberRole(operatorID, familyID uint, req *UpdateMemberRoleRequest) error {
	// 1. 验证操作者角色
	role, err := s.familyMemberDAO.GetMemberRole(operatorID, familyID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("不是该家庭成员")
		}
		return fmt.Errorf("获取角色失败: %w", err)
	}

	if role != model.RoleOwner {
		return errors.New("只有家庭创建者可以修改成员角色")
	}

	// 2. 检查目标用户是否为成员
	isMember, err := s.familyMemberDAO.IsMember(req.UserID, familyID)
	if err != nil {
		return fmt.Errorf("检查成员关系失败: %w", err)
	}
	if !isMember {
		return errors.New("目标用户不是该家庭成员")
	}

	// 3. 不能修改自己的角色
	if operatorID == req.UserID {
		return errors.New("不能修改自己的角色")
	}

	// 4. 更新角色
	newRole := model.FamilyRole(req.Role)
	if err := s.familyMemberDAO.UpdateMemberRole(req.UserID, familyID, newRole); err != nil {
		return fmt.Errorf("更新角色失败: %w", err)
	}

	return nil
}
