package model

import "time"

// FamilyRole 家庭角色
type FamilyRole string

const (
	RoleOwner FamilyRole = "owner"
	RoleAdult FamilyRole = "adult"
	RoleChild FamilyRole = "child"
)

// FamilyMember 家庭成员模型
type FamilyMember struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	FamilyID  uint       `gorm:"index;not null" json:"family_id"`
	UserID    uint       `gorm:"index;not null" json:"user_id"`
	Role      FamilyRole `gorm:"size:20;not null;default:'adult'" json:"role"`
	JoinedAt  time.Time  `json:"joined_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	// 关联
	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Family Family `gorm:"foreignKey:FamilyID" json:"family,omitempty"`
}

// TableName 指定表名
func (FamilyMember) TableName() string {
	return "family_members"
}
