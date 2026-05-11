package rag

import (
	"context"
	"fmt"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
)

// QueryTool RAG 知识查询工具
type QueryTool struct {
	ragSvc interface {
		Query(ctx context.Context, query string, limit int) ([]Document, error)
	}
}

// Document RAG 文档
type Document struct {
	ID      string
	Title   string
	Content string
	Score   float64
}

// NewQueryTool 创建 RAG 查询工具
func NewQueryTool(ragSvc interface {
	Query(ctx context.Context, query string, limit int) ([]Document, error)
}) *QueryTool {
	return &QueryTool{ragSvc: ragSvc}
}

// Name 返回工具名称
func (t *QueryTool) Name() string {
	return "rag_query"
}

// Description 返回工具描述
func (t *QueryTool) Description() string {
	return "查询健康知识库，获取关于疾病、症状、用药、检查等方面的专业健康信息。"
}

// Schema 返回工具参数模式
func (t *QueryTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "查询健康知识库",
		Properties: map[string]core.Property{
			"query": {
				Type:        "string",
				Description: "查询问题，如 \"高血压吃什么药\"、\"空腹血糖的正常范围是多少\"",
			},
			"limit": {
				Type:        "integer",
				Description: "返回结果数量，默认 3",
			},
		},
		Required: []string{"query"},
	}
}

// Execute 执行工具
func (t *QueryTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	query, err := tools.RequiredString(args, "query")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	limit := 3
	if val, ok := args["limit"].(float64); ok {
		limit = int(val)
	}
	if limit <= 0 || limit > 10 {
		limit = 3
	}

	// 查询 RAG
	documents, err := t.ragSvc.Query(ctx, query, limit)
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	// 格式化结果
	results := make([]map[string]any, 0, len(documents))
	for _, doc := range documents {
		results = append(results, map[string]any{
			"id":      doc.ID,
			"title":   doc.Title,
			"content": doc.Content,
			"score":   doc.Score,
		})
	}

	summary := fmt.Sprintf("找到 %d 条相关健康知识", len(results))
	if len(results) == 0 {
		summary = "未找到相关知识"
	}

	return tools.SuccessResult(
		map[string]any{
			"query":     query,
			"count":     len(results),
			"documents": results,
		},
		summary,
	), nil
}

// MockRAGService 模拟 RAG 服务（用于测试）
type MockRAGService struct{}

// Query 模拟查询
func (m *MockRAGService) Query(ctx context.Context, query string, limit int) ([]Document, error) {
	// 返回模拟结果
	return []Document{
		{
			ID:      "doc1",
			Title:   "高血压饮食建议",
			Content: "高血压患者应减少钠盐摄入，每日不超过6克。多吃蔬菜水果，限制饮酒。",
			Score:   0.95,
		},
		{
			ID:      "doc2",
			Title:   "血压正常范围",
			Content: "正常血压为收缩压<120mmHg且舒张压<80mmHg。高血压定义为收缩压≥140mmHg或舒张压≥90mmHg。",
			Score:   0.88,
		},
	}, nil
}
