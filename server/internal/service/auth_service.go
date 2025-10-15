package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/crypto"
	jwtpkg "github.com/whaike/life-assistant/internal/pkg/jwt"
	"github.com/whaike/life-assistant/internal/pkg/util"
	"github.com/whaike/life-assistant/internal/pkg/validator"
	"gorm.io/gorm"
)

// RegisterRequest 注册请求
type RegisterRequest struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	Token    string      `json:"token"`
	UserInfo interface{} `json:"user_info"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id"`
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	FamilyID uint   `json:"family_id"`
	Role     string `json:"role"`
}

// AuthService 认证服务
type AuthService struct {
	userDAO         *dao.UserDAO
	familyDAO       *dao.FamilyDAO
	familyMemberDAO *dao.FamilyMemberDAO
	db              *gorm.DB
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{
		userDAO:         dao.NewUserDAO(db),
		familyDAO:       dao.NewFamilyDAO(db),
		familyMemberDAO: dao.NewFamilyMemberDAO(db),
		db:              db,
	}
}

// Register 用户注册
func (s *AuthService) Register(req *RegisterRequest) (*AuthResponse, error) {
	// 1. 验证手机号格式
	if err := validator.ValidatePhone(req.Phone); err != nil {
		return nil, err
	}

	// 2. 验证密码强度
	if err := validator.ValidatePassword(req.Password); err != nil {
		return nil, err
	}

	// 3. 验证昵称
	if err := validator.ValidateNickname(req.Nickname); err != nil {
		return nil, err
	}

	// 4. 检查手机号是否已注册
	exists, err := s.userDAO.UserExists(req.Phone)
	if err != nil {
		return nil, fmt.Errorf("检查用户是否存在失败: %w", err)
	}
	if exists {
		return nil, errors.New("该手机号已被注册")
	}

	// 5. 加密密码
	hashedPassword, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 使用事务确保数据一致性
	var user model.User
	var family model.Family
	var member model.FamilyMember

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 6. 创建用户记录
		user = model.User{
			Phone:    req.Phone,
			Password: hashedPassword,
			Nickname: req.Nickname,
		}
		if err := tx.Create(&user).Error; err != nil {
			return fmt.Errorf("创建用户失败: %w", err)
		}

		// 7. 创建默认家庭
		family = model.Family{
			Name:       req.Nickname + "的家庭",
			InviteCode: util.GenerateInviteCode(),
		}
		if err := tx.Create(&family).Error; err != nil {
			return fmt.Errorf("创建家庭失败: %w", err)
		}

		// 8. 添加用户到家庭（角色：owner）
		member = model.FamilyMember{
			FamilyID: family.ID,
			UserID:   user.ID,
			Role:     model.RoleOwner,
			JoinedAt: time.Now(),
		}
		if err := tx.Create(&member).Error; err != nil {
			return fmt.Errorf("添加家庭成员失败: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 9. 生成JWT Token
	token, err := jwtpkg.GenerateToken(user.ID, family.ID, string(model.RoleOwner))
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	// 10. 返回Token和用户信息
	userInfo := UserInfo{
		ID:       user.ID,
		Phone:    user.Phone,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		FamilyID: family.ID,
		Role:     string(model.RoleOwner),
	}

	return &AuthResponse{
		Token:    token,
		UserInfo: userInfo,
	}, nil
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest) (*AuthResponse, error) {
	// 1. 验证手机号格式
	if err := validator.ValidatePhone(req.Phone); err != nil {
		return nil, err
	}

	// 2. 根据手机号查询用户
	user, err := s.userDAO.GetUserByPhone(req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 3. 验证密码
	if !crypto.CheckPassword(user.Password, req.Password) {
		return nil, errors.New("密码错误")
	}

	// 4. 查询用户的主家庭（第一个加入的家庭）
	members, err := s.familyMemberDAO.GetFamiliesByUser(user.ID)
	if err != nil || len(members) == 0 {
		return nil, errors.New("用户没有关联的家庭")
	}

	// 获取第一个家庭
	firstMember := members[0]

	// 5. 生成JWT Token
	token, err := jwtpkg.GenerateToken(user.ID, firstMember.FamilyID, string(firstMember.Role))
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	// 6. 返回Token和用户信息
	userInfo := UserInfo{
		ID:       user.ID,
		Phone:    user.Phone,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		FamilyID: firstMember.FamilyID,
		Role:     string(firstMember.Role),
	}

	return &AuthResponse{
		Token:    token,
		UserInfo: userInfo,
	}, nil
}
