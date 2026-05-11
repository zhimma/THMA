package health

import (
	"context"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
	"github.com/zhimma/grove/pkg/storage"
)

// MaterialService 健康资料服务
type MaterialService struct {
	db      *gorm.DB
	storage *storage.Manager
	flow    MaterialFlow
}

// MaterialFlow 材料处理流程接口
type MaterialFlow interface {
	StartMaterialParse(ctx context.Context, material *model.HealthSourceMaterial) (*MaterialFlowResult, error)
}

// MaterialFlowResult 流程结果
type MaterialFlowResult struct {
	TraceID       string
	Status        string
	FlowCode      string
	FlowType      string
	FlowVersion   string
	PromptVersion string
	Provider      string
	Model         string
	Parse         *MaterialParseResult
	FinishedAt    *time.Time
}

// MaterialParseResult 解析结果
type MaterialParseResult struct {
	Data    map[string]any
	Summary string
	Raw     string
}

// UploadTextMaterialInput 文本材料输入
type UploadTextMaterialInput struct {
	UserID         string
	FamilyMemberID string
	Title          string
	TextContent    string
}

// UploadFileMaterialInput 文件材料输入
type UploadFileMaterialInput struct {
	UserID         string
	FamilyMemberID string
	Title          string
	File           *multipart.FileHeader
}

// NewMaterialService 创建材料服务
func NewMaterialService(db *gorm.DB, storage *storage.Manager, flow MaterialFlow) *MaterialService {
	return &MaterialService{
		db:      db,
		storage: storage,
		flow:    flow,
	}
}

// CreateTextMaterial 创建文本材料
func (s *MaterialService) CreateTextMaterial(ctx context.Context, input UploadTextMaterialInput) (*model.HealthSourceMaterial, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	text := strings.TrimSpace(input.TextContent)
	if text == "" {
		return nil, pkgerrors.InvalidParams().WithMessage("健康材料文本不能为空")
	}

	material := model.HealthSourceMaterial{
		UserID:         input.UserID,
		FamilyMemberID: strings.TrimSpace(input.FamilyMemberID),
		SourceType:     "text",
		Title:          defaultString(input.Title, "健康材料"),
		TextContent:    text,
		ParseStatus:    "pending",
	}

	if err := s.db.WithContext(ctx).Create(&material).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 异步解析（如果有流程适配器）
	if s.flow != nil {
		go func() {
			_, _ = s.flow.StartMaterialParse(context.Background(), &material)
		}()
	}

	return &material, nil
}

// CreateUploadedMaterial 创建文件材料
func (s *MaterialService) CreateUploadedMaterial(ctx context.Context, input UploadFileMaterialInput) (*model.HealthSourceMaterial, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}
	if input.File == nil {
		return nil, pkgerrors.InvalidParams().WithMessage("上传文件不能为空")
	}
	if s.storage == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("存储服务未配置")
	}

	stored, err := s.storage.SaveUploadedFile(ctx, "", "health-materials/"+input.UserID, input.File)
	if err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	text := readMultipartText(input.File)

	material := model.HealthSourceMaterial{
		UserID:           input.UserID,
		FamilyMemberID:   strings.TrimSpace(input.FamilyMemberID),
		SourceType:       "upload",
		Title:            defaultString(input.Title, input.File.Filename),
		TextContent:      text,
		StorageDisk:      stored.Disk,
		StoragePath:      stored.Path,
		StorageURL:       stored.URL,
		OriginalFilename: stored.Filename,
		FileSize:         stored.Size,
		ParseStatus:      "pending",
	}

	if err := s.db.WithContext(ctx).Create(&material).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 异步解析
	if s.flow != nil {
		go func() {
			_, _ = s.flow.StartMaterialParse(context.Background(), &material)
		}()
	}

	return &material, nil
}

// ListMaterials 列出用户材料
func (s *MaterialService) ListMaterials(ctx context.Context, userID string) ([]model.HealthSourceMaterial, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var materials []model.HealthSourceMaterial
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&materials).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return materials, nil
}

// GetMaterial 获取材料详情
func (s *MaterialService) GetMaterial(ctx context.Context, userID, id string) (*model.HealthSourceMaterial, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var material model.HealthSourceMaterial
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&material).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("材料不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &material, nil
}

// GetMaterialStatus 获取材料状态
func (s *MaterialService) GetMaterialStatus(ctx context.Context, userID, id string) (map[string]any, error) {
	material, err := s.GetMaterial(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"id":            material.ID,
		"status":        material.ParseStatus,
		"title":         material.Title,
		"source_type":   material.SourceType,
		"parse_error":   material.ParseError,
		"parsed_at":     material.ParsedAt,
		"created_at":    material.CreatedAt,
	}, nil
}

// ReparseMaterial 重新解析材料
func (s *MaterialService) ReparseMaterial(ctx context.Context, userID, id string) (*model.HealthSourceMaterial, error) {
	material, err := s.GetMaterial(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	// 重置解析状态
	material.ParseStatus = "pending"
	material.ParseError = ""
	if err := s.db.WithContext(ctx).Save(material).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 触发异步解析
	if s.flow != nil {
		go func() {
			_, _ = s.flow.StartMaterialParse(context.Background(), material)
		}()
	}

	return material, nil
}

// DeleteMaterial 删除材料
func (s *MaterialService) DeleteMaterial(ctx context.Context, userID, id string) error {
	if s.db == nil {
		return pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var material model.HealthSourceMaterial
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&material).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return pkgerrors.NotFound().WithMessage("材料不存在")
		}
		return pkgerrors.Internal().WithCause(err)
	}

	// 删除存储文件（如果存在）
	// TODO: 实现存储删除
	if material.StoragePath != "" && s.storage != nil {
		// _ = s.storage.Delete(ctx, material.StorageDisk, material.StoragePath)
	}

	if err := s.db.WithContext(ctx).Delete(&material).Error; err != nil {
		return pkgerrors.Internal().WithCause(err)
	}

	return nil
}

// readMultipartText 读取 multipart 文件中的文本
func readMultipartText(file *multipart.FileHeader) string {
	if file == nil {
		return ""
	}

	f, err := file.Open()
	if err != nil {
		return ""
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return ""
	}

	// 限制文本大小
	if len(content) > 1024*1024 { // 1MB
		content = content[:1024*1024]
	}

	return string(content)
}

// defaultString 返回默认值
func defaultString(val, defaultVal string) string {
	if strings.TrimSpace(val) == "" {
		return defaultVal
	}
	return val
}
