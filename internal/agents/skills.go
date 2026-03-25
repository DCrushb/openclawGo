package agents

import (
	"context"
	"fmt"
	"sync"

	"github.com/openclaw/openclaw-go/pkg/models"
)

// Skill 技能接口
type Skill interface {
	Name() string
	Description() string
	Execute(ctx context.Context, args ...string) (any, error)
}

// SkillRegistry 技能注册表
type SkillRegistry struct {
	skills map[string]Skill
	mu     sync.RWMutex
}

// NewSkillRegistry 创建新的技能注册表
func NewSkillRegistry() *SkillRegistry {
	return &SkillRegistry{
		skills: make(map[string]Skill),
	}
}

// Register 注册技能
func (r *SkillRegistry) Register(name string, skill Skill) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.skills[name]; exists {
		return fmt.Errorf("skill already registered: %s", name)
	}

	r.skills[name] = skill
	return nil
}

// Unregister 注销技能
func (r *SkillRegistry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.skills, name)
}

// Get 获取技能
func (r *SkillRegistry) Get(name string) (Skill, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	skill, ok := r.skills[name]
	return skill, ok
}

// Execute 执行技能
func (r *SkillRegistry) Execute(ctx context.Context, name string, args ...string) (any, error) {
	skill, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("skill not found: %s", name)
	}

	return skill.Execute(ctx, args...)
}

// List 列出所有技能
func (r *SkillRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.skills))
	for name := range r.skills {
		names = append(names, name)
	}
	return names
}

// Tool 工具接口
type Tool interface {
	Name() string
	Description() string
	Schema() map[string]interface{}
	Execute(ctx context.Context, args map[string]interface{}) (any, error)
}

// ToolRegistry 工具注册表
type ToolRegistry struct {
	tools map[string]Tool
	mu    sync.RWMutex
}

// NewToolRegistry 创建新的工具注册表
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

// Register 注册工具
func (r *ToolRegistry) Register(name string, tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool already registered: %s", name)
	}

	r.tools[name] = tool
	return nil
}

// Unregister 注销工具
func (r *ToolRegistry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.tools, name)
}

// Get 获取工具
func (r *ToolRegistry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.tools[name]
	return tool, ok
}

// Execute 执行工具
func (r *ToolRegistry) Execute(ctx context.Context, name string, args map[string]interface{}) (any, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}

	return tool.Execute(ctx, args)
}

// List 列出所有工具
func (r *ToolRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// Schemas 获取所有工具的 schema
func (r *ToolRegistry) Schemas() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schemas := make(map[string]interface{})
	for name, tool := range r.tools {
		schemas[name] = tool.Schema()
	}
	return schemas
}
