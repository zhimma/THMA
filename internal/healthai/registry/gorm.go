package registry

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
)

type GormRegistry struct {
	db *gorm.DB
}

func NewGormRegistry(db *gorm.DB) *GormRegistry {
	return &GormRegistry{db: db}
}

func (r *GormRegistry) GetPrompt(ctx context.Context, code, version string) (PromptTemplate, error) {
	if r == nil || r.db == nil {
		return PromptTemplate{}, fmt.Errorf("registry: database is not configured")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return PromptTemplate{}, fmt.Errorf("registry: prompt code is required")
	}

	query := r.db.WithContext(ctx).Where("code = ? AND status = ?", code, "active")
	if strings.TrimSpace(version) != "" {
		query = query.Where("version = ?", strings.TrimSpace(version))
	}

	var prompt model.AIPromptTemplate
	if err := query.Order("created_at DESC").First(&prompt).Error; err != nil {
		return PromptTemplate{}, err
	}
	return PromptTemplate{
		Code:    prompt.Code,
		Version: prompt.Version,
		Locale:  prompt.Locale,
		Content: prompt.Content,
		Inputs:  prompt.InputSchema,
	}, nil
}

func (r *GormRegistry) GetSchema(ctx context.Context, code, version string) (SchemaContract, error) {
	if r == nil || r.db == nil {
		return SchemaContract{}, fmt.Errorf("registry: database is not configured")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return SchemaContract{}, fmt.Errorf("registry: schema code is required")
	}

	query := r.db.WithContext(ctx).Where("code = ? AND status = ?", code, "active")
	if strings.TrimSpace(version) != "" {
		query = query.Where("version = ?", strings.TrimSpace(version))
	}

	var schema model.AISchemaContract
	if err := query.Order("created_at DESC").First(&schema).Error; err != nil {
		return SchemaContract{}, err
	}
	return SchemaContract{
		Code:    schema.Code,
		Version: schema.Version,
		Schema:  schema.Schema,
	}, nil
}
