package service

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
	"github.com/zhimma/grove/pkg/auth"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

type AuthService struct {
	tokenManager *auth.Manager
	db           *gorm.DB
}

type IssueAccessTokenInput struct {
	UserID string
}

type IssueAccessTokenOutput struct {
	UserID      string
	AccessToken string
	TokenType   string
}

type PhoneLoginInput struct {
	Phone string
	Code  string
}

type SendSMSCodeInput struct {
	Phone string
}

type PhoneLoginOutput struct {
	UserID       string
	Phone        string
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	TokenType    string
}

type RefreshTokenInput struct {
	RefreshToken string
}

type MeInput struct {
	UserID string
}

type MeOutput struct {
	UserID    string
	Name      string
	Email     string
	Phone     string
	Nickname  string
	AvatarURL string
}

func NewAuthService(tokenManager *auth.Manager, db ...*gorm.DB) *AuthService {
	s := &AuthService{tokenManager: tokenManager}
	if len(db) > 0 {
		s.db = db[0]
	}
	return s
}

func (s *AuthService) IssueAccessToken(_ context.Context, input IssueAccessTokenInput) (IssueAccessTokenOutput, error) {
	if s.tokenManager == nil {
		return IssueAccessTokenOutput{}, pkgerrors.ServiceUnavailable().WithMessage("令牌管理器未配置")
	}

	userID := strings.TrimSpace(input.UserID)
	if userID == "" {
		userID = "api-user"
	}

	token, err := s.tokenManager.IssueAccessToken(userID)
	if err != nil {
		return IssueAccessTokenOutput{}, pkgerrors.Internal().WithCause(err)
	}

	return IssueAccessTokenOutput{
		UserID:      userID,
		AccessToken: token,
		TokenType:   "Bearer",
	}, nil
}

func (s *AuthService) SendSMSCode(_ context.Context, input SendSMSCodeInput) error {
	phone := normalizePhone(input.Phone)
	if phone == "" {
		return pkgerrors.InvalidParams().WithMessage("手机号不能为空")
	}
	return nil
}

func (s *AuthService) PhoneLogin(ctx context.Context, input PhoneLoginInput) (PhoneLoginOutput, error) {
	if s.tokenManager == nil {
		return PhoneLoginOutput{}, pkgerrors.ServiceUnavailable().WithMessage("令牌管理器未配置")
	}
	phone := normalizePhone(input.Phone)
	if phone == "" {
		return PhoneLoginOutput{}, pkgerrors.InvalidParams().WithMessage("手机号不能为空")
	}
	if strings.TrimSpace(input.Code) != "123456" {
		return PhoneLoginOutput{}, pkgerrors.Unauthorized().WithMessage("短信验证码不正确")
	}

	userID := "phone-" + phone
	if s.db != nil {
		if err := s.upsertPhoneUser(ctx, userID, phone); err != nil {
			return PhoneLoginOutput{}, err
		}
		if err := s.ensureDefaultFamilyMember(ctx, userID, phone); err != nil {
			return PhoneLoginOutput{}, err
		}
	}

	pair, err := s.tokenManager.GenerateTokenPairWithClaims(auth.ClaimsInput{
		UserID:   userID,
		UserType: "api",
	})
	if err != nil {
		return PhoneLoginOutput{}, pkgerrors.Internal().WithCause(err)
	}

	return PhoneLoginOutput{
		UserID:       userID,
		Phone:        phone,
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
		TokenType:    pair.TokenType,
	}, nil
}

func (s *AuthService) RefreshToken(_ context.Context, input RefreshTokenInput) (PhoneLoginOutput, error) {
	if s.tokenManager == nil {
		return PhoneLoginOutput{}, pkgerrors.ServiceUnavailable().WithMessage("令牌管理器未配置")
	}
	refreshToken := strings.TrimSpace(input.RefreshToken)
	if refreshToken == "" {
		return PhoneLoginOutput{}, pkgerrors.InvalidParams().WithMessage("刷新令牌不能为空")
	}
	claims, err := s.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return PhoneLoginOutput{}, pkgerrors.Unauthorized().WithMessage("刷新令牌无效").WithCause(err)
	}
	pair, err := s.tokenManager.GenerateTokenPairWithClaims(auth.ClaimsInput{
		UserID:   claims.UserID,
		UserType: claims.UserType,
		Email:    claims.Email,
		RoleID:   claims.RoleID,
		IsSuper:  claims.IsSuper,
	})
	if err != nil {
		return PhoneLoginOutput{}, pkgerrors.Internal().WithCause(err)
	}
	return PhoneLoginOutput{
		UserID:       claims.UserID,
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
		TokenType:    pair.TokenType,
	}, nil
}

func (s *AuthService) Me(ctx context.Context, input MeInput) (MeOutput, error) {
	userID := strings.TrimSpace(input.UserID)
	if userID == "" {
		return MeOutput{}, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	user, err := model.FindUserByID(ctx, s.db, userID)
	if err != nil {
		return MeOutput{}, err
	}

	out := MeOutput{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
	}
	if s.db != nil {
		var profile model.UserPhoneProfile
		err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
		if err != nil && !stderrors.Is(err, gorm.ErrRecordNotFound) {
			return MeOutput{}, pkgerrors.Internal().WithCause(err)
		}
		if err == nil {
			out.Phone = profile.Phone
			out.Nickname = profile.Nickname
			out.AvatarURL = profile.AvatarURL
		}
	}
	return out, nil
}

func (s *AuthService) upsertPhoneUser(ctx context.Context, userID, phone string) error {
	now := time.Now()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		err := tx.Where("id = ?", userID).First(&user).Error
		if err != nil {
			if !stderrors.Is(err, gorm.ErrRecordNotFound) {
				return pkgerrors.Internal().WithCause(err)
			}
			user = model.User{
				Base:  model.Base{ID: userID},
				Name:  phone,
				Email: fmt.Sprintf("%s@phone.local", phone),
			}
			if err := tx.Create(&user).Error; err != nil {
				return pkgerrors.Internal().WithCause(err)
			}
		}

		var profile model.UserPhoneProfile
		err = tx.Where("phone = ?", phone).First(&profile).Error
		if err != nil {
			if !stderrors.Is(err, gorm.ErrRecordNotFound) {
				return pkgerrors.Internal().WithCause(err)
			}
			profile = model.UserPhoneProfile{
				UserID:      user.ID,
				Phone:       phone,
				Nickname:    phone,
				LastLoginAt: &now,
			}
			if err := tx.Create(&profile).Error; err != nil {
				return pkgerrors.Internal().WithCause(err)
			}
			return nil
		}

		profile.UserID = user.ID
		profile.LastLoginAt = &now
		if profile.Nickname == "" {
			profile.Nickname = phone
		}
		if err := tx.Save(&profile).Error; err != nil {
			return pkgerrors.Internal().WithCause(err)
		}
		return nil
	})
}

func (s *AuthService) ensureDefaultFamilyMember(ctx context.Context, userID, phone string) error {
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.FamilyMember{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return pkgerrors.Internal().WithCause(err)
	}
	if count > 0 {
		return nil
	}
	member := model.FamilyMember{
		UserID:       userID,
		Name:         phone,
		Relationship: "self",
		Phone:        phone,
		IsDefault:    true,
	}
	if err := s.db.WithContext(ctx).Create(&member).Error; err != nil {
		return pkgerrors.Internal().WithCause(err)
	}
	return nil
}

func normalizePhone(phone string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(phone) {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
