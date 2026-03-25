package models

import "time"

// AgentState Agent 状态
type AgentState string

const (
	AgentStateIdle    AgentState = "idle"
	AgentStateBusy    AgentState = "busy"
	AgentStateError   AgentState = "error"
	AgentStateStopped AgentState = "stopped"
)

// ProviderConfig LLM 提供商配置
type ProviderConfig struct {
	Name        string            `yaml:"name" json:"name"`
	Type        string            `yaml:"type" json:"type"`        // anthropic, openai, etc.
	APIKey      string            `yaml:"api_key" json:"api_key"`
	BaseURL     string            `yaml:"base_url" json:"base_url"`
	Model       string            `yaml:"model" json:"model"`
	MaxTokens   int               `yaml:"max_tokens" json:"max_tokens"`
	Temperature float64           `yaml:"temperature" json:"temperature"`
	Extra       map[string]string `yaml:"extra,omitempty" json:"extra,omitempty"`
}

// AgentConfig Agent 配置
type AgentConfig struct {
	ID              string                    `yaml:"id" json:"id"`
	Name            string                    `yaml:"name" json:"name"`
	Description     string                    `yaml:"description,omitempty" json:"description,omitempty"`
	DefaultProvider string                    `yaml:"default_provider" json:"default_provider"`
	Providers       map[string]ProviderConfig `yaml:"providers" json:"providers"`
	Skills          []string                  `verifier:"skills" json:"skills"`
	Tools           []string                  `yaml:"tools" json:"tools"`
	SystemPrompt    string                    `yaml:"system_prompt,omitempty" json:"system_prompt,omitempty"`
}

// Agent Agent 实例
type Agent struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Config    *AgentConfig   `json:"config,omitempty"`
	State     AgentState     `json:"state"`
	Stats     *AgentStats    `json:"stats"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// AgentStats Agent 统计信息
type AgentStats struct {
	TotalMessages    int64     `json:"total_messages"`
	TotalTokens      int64     `json:"total_tokens"`
	TotalErrors      int64     `json:"total_errors"`
	AverageLatency   float64   `json:"average_latency"`  // 毫秒
	LastActiveAt     time.Time `json:"last_active_at"`
}

// Context 上下文
type Context struct {
	SessionID   string            `json:"session_id"`
	UserID      string            `json:"user_id"`
	Channel     string            `json:"channel"`
	Messages    []*Message        `json:"messages"`
	Metadata    map[string]string  `json:"metadata"`
	Variables   map[string]any    `json:"variables"`
}

// GetVariable 安全获取变量
func (c *Context) GetVariable(key string) (any, bool) {
	if c.Variables == nil {
		return nil, false
	}
	val, ok := c.Variables[key]
	return val, ok
}

// SetVariable 设置变量
func (c *Context) SetVariable(key string, value any) {
	if c.Variables == nil {
		c.Variables = make(map[string]any)
	}
	c.Variables[key] = value
}
