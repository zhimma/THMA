package tools

import (
	"github.com/zhimma/grove/internal/healthai/agent/core"
)

// Registry 工具注册表
type Registry struct {
	registry *core.ToolRegistry
}

// NewRegistry 创建新的工具注册表
func NewRegistry() *Registry {
	return &Registry{
		registry: core.NewToolRegistry(),
	}
}

// Register 注册工具
func (r *Registry) Register(tool core.Tool) {
	r.registry.Register(tool)
}

// Get 获取工具
func (r *Registry) Get(name string) (core.Tool, bool) {
	return r.registry.Get(name)
}

// List 列出所有工具
func (r *Registry) List() []core.Tool {
	return r.registry.List()
}

// ToPromptFormat 生成工具描述用于 LLM Prompt
func (r *Registry) ToPromptFormat() string {
	return r.registry.ToPromptFormat()
}

// CoreRegistry 返回核心注册表
func (r *Registry) CoreRegistry() *core.ToolRegistry {
	return r.registry
}

// RegisterAll 批量注册工具
func (r *Registry) RegisterAll(tools []core.Tool) {
	for _, tool := range tools {
		r.Register(tool)
	}
}

// MustGet 获取工具，如果不存在则 panic
func (r *Registry) MustGet(name string) core.Tool {
	tool, ok := r.Get(name)
	if !ok {
		panic("tool not found: " + name)
	}
	return tool
}
