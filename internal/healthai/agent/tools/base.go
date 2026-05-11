package tools

import (
	"context"
	"fmt"

	"github.com/zhimma/grove/internal/healthai/agent/core"
)

// BaseTool 基础工具实现
type BaseTool struct {
	name        string
	description string
	schema      core.ToolSchema
	executeFn   func(ctx context.Context, args map[string]any) (core.ToolResult, error)
}

// NewBaseTool 创建基础工具
func NewBaseTool(name, description string, schema core.ToolSchema, executeFn func(ctx context.Context, args map[string]any) (core.ToolResult, error)) *BaseTool {
	return &BaseTool{
		name:        name,
		description: description,
		schema:      schema,
		executeFn:   executeFn,
	}
}

// Name 返回工具名称
func (t *BaseTool) Name() string {
	return t.name
}

// Description 返回工具描述
func (t *BaseTool) Description() string {
	return t.description
}

// Schema 返回工具参数模式
func (t *BaseTool) Schema() core.ToolSchema {
	return t.schema
}

// Execute 执行工具
func (t *BaseTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	if t.executeFn == nil {
		return core.ToolResult{}, fmt.Errorf("tool %s has no execute function", t.name)
	}
	return t.executeFn(ctx, args)
}

// RequiredString 从参数中获取必需的字符串
func RequiredString(args map[string]any, key string) (string, error) {
	val, ok := args[key]
	if !ok || val == nil {
		return "", fmt.Errorf("missing required parameter: %s", key)
	}
	s, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("parameter %s must be a string", key)
	}
	return s, nil
}

// OptionalString 从参数中获取可选的字符串
func OptionalString(args map[string]any, key, defaultValue string) string {
	val, ok := args[key]
	if !ok || val == nil {
		return defaultValue
	}
	s, ok := val.(string)
	if !ok {
		return defaultValue
	}
	return s
}

// RequiredFloat64 从参数中获取必需的 float64
func RequiredFloat64(args map[string]any, key string) (float64, error) {
	val, ok := args[key]
	if !ok || val == nil {
		return 0, fmt.Errorf("missing required parameter: %s", key)
	}

	switch v := val.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	default:
		return 0, fmt.Errorf("parameter %s must be a number", key)
	}
}

// OptionalFloat64 从参数中获取可选的 float64
func OptionalFloat64(args map[string]any, key string, defaultValue float64) float64 {
	val, ok := args[key]
	if !ok || val == nil {
		return defaultValue
	}

	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return defaultValue
	}
}

// RequiredBool 从参数中获取必需的 bool
func RequiredBool(args map[string]any, key string) (bool, error) {
	val, ok := args[key]
	if !ok || val == nil {
		return false, fmt.Errorf("missing required parameter: %s", key)
	}
	b, ok := val.(bool)
	if !ok {
		return false, fmt.Errorf("parameter %s must be a boolean", key)
	}
	return b, nil
}

// OptionalBool 从参数中获取可选的 bool
func OptionalBool(args map[string]any, key string, defaultValue bool) bool {
	val, ok := args[key]
	if !ok || val == nil {
		return defaultValue
	}
	b, ok := val.(bool)
	if !ok {
		return defaultValue
	}
	return b
}

// StringArray 从参数中获取字符串数组
func StringArray(args map[string]any, key string) ([]string, error) {
	val, ok := args[key]
	if !ok || val == nil {
		return nil, nil
	}

	arr, ok := val.([]any)
	if !ok {
		return nil, fmt.Errorf("parameter %s must be an array", key)
	}

	result := make([]string, 0, len(arr))
	for _, v := range arr {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("all elements in %s must be strings", key)
		}
		result = append(result, s)
	}
	return result, nil
}

// SuccessResult 创建成功结果
func SuccessResult(data map[string]any, summary string) core.ToolResult {
	return core.ToolResult{
		Data:    data,
		Summary: summary,
	}
}

// ErrorResult 创建错误结果
func ErrorResult(err error) core.ToolResult {
	return core.ToolResult{
		Data: map[string]any{
			"error": err.Error(),
			"success": false,
		},
		Summary: fmt.Sprintf("执行失败: %s", err.Error()),
	}
}
