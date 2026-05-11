package core

import (
	"context"
	"time"
)

// SimpleMemoryManager 简单的内存管理器实现
type SimpleMemoryManager struct {
	memories map[string]Memory
}

// NewSimpleMemoryManager 创建新的内存管理器
func NewSimpleMemoryManager() *SimpleMemoryManager {
	return &SimpleMemoryManager{
		memories: make(map[string]Memory),
	}
}

// Load 加载用户记忆
func (m *SimpleMemoryManager) Load(ctx context.Context, userID string) (Memory, error) {
	if mem, ok := m.memories[userID]; ok {
		return mem, nil
	}
	return Memory{
		UserID: userID,
		Items:  []MemoryItem{},
		Preferences: Preferences{
			CommunicationStyle: "casual",
			ReminderFrequency:  "weekly",
			TopicsOfInterest:   []string{},
		},
	}, nil
}

// Save 保存记忆项
func (m *SimpleMemoryManager) Save(ctx context.Context, userID string, item MemoryItem) error {
	mem, ok := m.memories[userID]
	if !ok {
		mem = Memory{
			UserID: userID,
			Items:  []MemoryItem{},
		}
	}

	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}

	mem.Items = append(mem.Items, item)
	m.memories[userID] = mem
	return nil
}

// SetPreferences 设置用户偏好
func (m *SimpleMemoryManager) SetPreferences(ctx context.Context, userID string, prefs Preferences) error {
	mem, ok := m.memories[userID]
	if !ok {
		mem = Memory{
			UserID:  userID,
			Items:   []MemoryItem{},
		}
	}
	mem.Preferences = prefs
	m.memories[userID] = mem
	return nil
}

// Clear 清空用户记忆（用于测试）
func (m *SimpleMemoryManager) Clear(userID string) {
	delete(m.memories, userID)
}
