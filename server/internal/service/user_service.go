package service

import (
	"errors"
	"fmt"

	"github.com/whaike/life-assistant/internal/dao"
	jwtpkg "github.com/whaike/life-assistant/internal/pkg/jwt"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	userDAO         *dao.UserDAO
	familyDAO       *dao.FamilyDAO
	familyMemberDAO *dao.FamilyMemberDAO
}

// NewUserService 创建UserService实例
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		userDAO:         dao.NewUserDAO(db),
		familyDAO:       dao.NewFamilyDAO(db),
		familyMemberDAO: dao.NewFamilyMemberDAO(db),
	}
}

// FamilyListItem 家庭列表项
type FamilyListItem struct {
	FamilyID    uint   `json:"family_id"`
	FamilyName  string `json:"family_name"`
	MyRole      string `json:"my_role"`
	MemberCount int64  `json:"member_count"`
	IsCurrent   bool   `json:"is_current"`
}

// FamilyListResponse 家庭列表响应
type FamilyListResponse struct {
	CurrentFamilyID uint             `json:"current_family_id"`
	Families        []FamilyListItem `json:"families"`
}

// SwitchFamilyResponse 切换家庭响应
type SwitchFamilyResponse struct {
	Token      string `json:"token"`
	FamilyID   uint   `json:"family_id"`
	FamilyName string `json:"family_name"`
	MyRole     string `json:"my_role"`
}

// GetUserFamilies 获取用户所有家庭
func (s *UserService) GetUserFamilies(userID, currentFamilyID uint) (*FamilyListResponse, error) {
	// 获取用户所属的所有家庭
	members, err := s.familyMemberDAO.GetFamiliesByUser(userID)
	if err != nil {
		logger.Error("获取用户家庭列表失败", zap.Uint("user_id", userID), zap.Error(err))
		return nil, fmt.Errorf("获取家庭列表失败: %w", err)
	}

	families := make([]FamilyListItem, 0, len(members))
	for _, member := range members {
		// 统计成员数
		memberCount, err := s.familyMemberDAO.CountMembers(member.FamilyID)
		if err != nil {
			logger.Warn("统计家庭成员失败", zap.Uint("family_id", member.FamilyID), zap.Error(err))
			memberCount = 0
		}

		families = append(families, FamilyListItem{
			FamilyID:    member.FamilyID,
			FamilyName:  member.Family.Name,
			MyRole:      string(member.Role),
			MemberCount: memberCount,
			IsCurrent:   member.FamilyID == currentFamilyID,
		})
	}

	logger.Info("获取用户家庭列表成功",
		zap.Uint("user_id", userID),
		zap.Int("family_count", len(families)),
	)

	return &FamilyListResponse{
		CurrentFamilyID: currentFamilyID,
		Families:        families,
	}, nil
}

// SwitchFamily 切换家庭
func (s *UserService) SwitchFamily(userID, targetFamilyID uint) (*SwitchFamilyResponse, error) {
	// 1. 验证用户是否为目标家庭成员
	isMember, err := s.familyMemberDAO.IsMember(userID, targetFamilyID)
	if err != nil {
		logger.Error("检查家庭成员失败",
			zap.Uint("user_id", userID),
			zap.Uint("family_id", targetFamilyID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("验证权限失败: %w", err)
	}

	if !isMember {
		logger.Warn("用户尝试切换到非成员家庭",
			zap.Uint("user_id", userID),
			zap.Uint("family_id", targetFamilyID),
		)
		return nil, errors.New("您不是该家庭成员")
	}

	// 2. 获取用户在目标家庭的角色和家庭信息
	familyInfo, err := s.familyMemberDAO.GetFamilyInfoByUserID(userID, targetFamilyID)
	if err != nil {
		logger.Error("获取家庭信息失败",
			zap.Uint("user_id", userID),
			zap.Uint("family_id", targetFamilyID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("获取家庭信息失败: %w", err)
	}

	// 3. 生成新的JWT Token
	token, err := jwtpkg.GenerateToken(userID, targetFamilyID, familyInfo.Role)
	if err != nil {
		logger.Error("生成Token失败",
			zap.Uint("user_id", userID),
			zap.Uint("family_id", targetFamilyID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	logger.Info("用户切换家庭成功",
		zap.Uint("user_id", userID),
		zap.Uint("target_family_id", targetFamilyID),
		zap.String("role", familyInfo.Role),
	)

	return &SwitchFamilyResponse{
		Token:      token,
		FamilyID:   familyInfo.FamilyID,
		FamilyName: familyInfo.FamilyName,
		MyRole:     familyInfo.Role,
	}, nil
}
