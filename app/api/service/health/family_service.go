package health

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

// FamilyService 家庭成员服务
type FamilyService struct {
	db *gorm.DB
}

// NewFamilyService 创建家庭成员服务
func NewFamilyService(db *gorm.DB) *FamilyService {
	return &FamilyService{db: db}
}

// CreateFamilyMemberInput 创建家庭成员输入
type CreateFamilyMemberInput struct {
	UserID       string
	Name         string
	Relationship string
	Gender       string
	BirthDate    string
	Phone        string
	Note         string
	IsDefault    bool
}

// UpdateFamilyMemberInput 更新家庭成员输入
type UpdateFamilyMemberInput = CreateFamilyMemberInput

// ListFamilyMembers 列出家庭成员
func (s *FamilyService) ListFamilyMembers(ctx context.Context, userID string) ([]model.FamilyMember, error) {
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var members []model.FamilyMember
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&members).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return members, nil
}

// CreateFamilyMember 创建家庭成员
func (s *FamilyService) CreateFamilyMember(ctx context.Context, input CreateFamilyMemberInput) (*model.FamilyMember, error) {
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	member := model.FamilyMember{
		UserID:       input.UserID,
		Name:         strings.TrimSpace(input.Name),
		Relationship: strings.TrimSpace(input.Relationship),
		Gender:       input.Gender,
		Phone:        input.Phone,
		Note:         input.Note,
	}

	if input.BirthDate != "" {
		if t, err := time.Parse("YYYY-MM-DD", input.BirthDate); err == nil {
			member.BirthDate = &t
		}
	}

	// 如果是默认成员，更新其他成员为非默认
	if input.IsDefault {
		if err := s.db.WithContext(ctx).
			Model(&model.FamilyMember{}).
			Where("user_id = ?", input.UserID).
			Update("is_default", false).Error; err != nil {
			return nil, pkgerrors.Internal().WithCause(err)
		}
		member.IsDefault = true
	}

	if err := s.db.WithContext(ctx).Create(&member).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return &member, nil
}

// UpdateFamilyMember 更新家庭成员
func (s *FamilyService) UpdateFamilyMember(ctx context.Context, id string, input UpdateFamilyMemberInput) (*model.FamilyMember, error) {
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var member model.FamilyMember
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, input.UserID).
		First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("家庭成员不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 更新字段
	updates := map[string]interface{}{}
	if input.Name != "" {
		updates["name"] = strings.TrimSpace(input.Name)
	}
	if input.Relationship != "" {
		updates["relationship"] = strings.TrimSpace(input.Relationship)
	}
	if input.Gender != "" {
		updates["gender"] = input.Gender
	}
	if input.Phone != "" {
		updates["phone"] = input.Phone
	}
	if input.Note != "" {
		updates["note"] = input.Note
	}
	if input.BirthDate != "" {
		if t, err := time.Parse("YYYY-MM-DD", input.BirthDate); err == nil {
			updates["birth_date"] = t
		}
	}

	if err := s.db.WithContext(ctx).
		Model(&member).
		Updates(updates).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 处理默认设置
	if input.IsDefault && !member.IsDefault {
		if err := s.db.WithContext(ctx).
			Model(&model.FamilyMember{}).
			Where("user_id = ?", input.UserID).
			Update("is_default", false).Error; err != nil {
			return nil, pkgerrors.Internal().WithCause(err)
		}
		s.db.WithContext(ctx).Model(&member).Update("is_default", true)
	}

	return &member, nil
}

// DeleteFamilyMember 删除家庭成员
func (s *FamilyService) DeleteFamilyMember(ctx context.Context, userID, id string) error {
	if userID == "" {
		return pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var member model.FamilyMember
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return pkgerrors.NotFound().WithMessage("家庭成员不存在")
		}
		return pkgerrors.Internal().WithCause(err)
	}

	if err := s.db.WithContext(ctx).Delete(&member).Error; err != nil {
		return pkgerrors.Internal().WithCause(err)
	}

	return nil
}

// GetDefaultFamilyMember 获取默认家庭成员
func (s *FamilyService) GetDefaultFamilyMember(ctx context.Context, userID string) (*model.FamilyMember, error) {
	var member model.FamilyMember
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND is_default = ?", userID, true).
		First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &member, nil
}

// GetFamilyMember 获取家庭成员详情
func (s *FamilyService) GetFamilyMember(ctx context.Context, userID, id string) (*model.FamilyMember, error) {
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var member model.FamilyMember
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("家庭成员不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &member, nil
}
