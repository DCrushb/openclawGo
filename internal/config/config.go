package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	Agent       AgentConfig       `yaml:"agent"`
	Channels    []ChannelConfig   `yaml:"channels"`
	Memory      MemoryConfig      `yaml:"memory"`
	Security    SecurityConfig     `yaml:"security"`
	Extensions  []ExtensionConfig `yaml:"extensions"`
	CLI         CLIConfig         `yaml:"cli"`
	Log         LogConfig         `yaml:"log"`
}

type AgentConfig struct {
	DefaultProvider string                        `yaml:"default_provider"`
	Providers       map[string]ProviderConfig     `yaml:"providers"`
	SystemPrompt    string                        `yaml:"system_prompt,omitempty"`
	MaxTokens       int                           `yaml:"max_tokens"`
	Temperature     float64                       `yaml:"temperature"`
	Timeout         int                           `yaml:"timeout"` // 秒
}

type ProviderConfig struct {
	Type        string            `yaml:"type"`
	APIKey      string            `yaml:"api_key"`
	BaseURL     string            `yaml:"base_url,omitempty"`
	Model       string            `yaml:"model"`
	MaxTokens   int               `yaml:"max_tokens,omitempty"`
	Temperature float64           `yaml:"temperature,omitempty"`
}

type ChannelConfig struct {
	Name     string            `yaml:"name"`
	Type     string            `yaml:"type"` // discord, telegram, slack, etc.
	Enabled  bool              `yaml:"enabled"`
	Settings map[string]string `yaml:"settings"`
}

type MemoryConfig struct {
	Type          string `yaml:"type"` // memory, sqlite, postgres, redis
	Path          string `yaml:"path,omitempty"`
	MaxMessages   int    `yaml:"max_messages"`
	VectorDB      string `yaml:"vector_db,omitempty"`
	VectorDBURL   string `yaml:"vector_db_url,omitempty"`
}

type SecurityConfig struct {
	Enabled          bool     `yaml:"enabled"`
	AdminUsers       []string `yaml:"admin_users"`
	AllowedChannels  []string `yaml:"allowed_channels"`
	RateLimit        int      `yaml:"rate_limit"` // 每分钟请求数
	SecretsPath      string   `yaml:"secrets_path,omitempty"`
}

type ExtensionConfig struct {
	Name    string            `yaml:"name"`
	Enabled bool              `yaml:"enabled"`
	Config  map[string]string `yaml:"config,omitempty"`
}

type CLIConfig struct {
	PromptSymbol string `yaml:"prompt_symbol"`
	ShowWelcome  bool   `yaml:"show_welcome"`
	HistoryFile  string `yaml:"history_file"`
}

type LogConfig struct {
	Level  string `yaml:"level"`  // debug, info, warn, error
	Format string `yaml:"format"` // json, text
	File   string `yaml:"file,omitempty"`
}

// Load 从配置文件加载配置
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// 设置默认值
	v.SetDefault("agent.default_provider", "anthropic")
	v.SetDefault("agent.max_tokens", 4096)
	v.SetDefault("agent.temperature", 0.7)
	v.SetDefault("agent.timeout", 120)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")

	// 设置配置文件路径
	if configPath == "" {
		// 尝试多个默认路径
		homeDir, _ := os.UserHomeDir()
		possiblePaths := []string{
			"openclaw.yaml",
			"openclaw.yml",
			filepath.Join(homeDir, ".openclaw", "config.yaml"),
			filepath.Join(homeDir, ".config", "openclaw", "config.yaml"),
		}

		for _, path := range possiblePaths {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}
	}

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("openclaw")
		v.SetConfigType("yaml")

		// 添加配置文件搜索路径
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.openclaw")
		v.AddConfigPath("$HOME/.config/openclaw")
		v.AddConfigPath("/etc/openclaw")
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

// Save 保存配置到文件
func (c *Config) Save(path string) error {
	// 实现保存逻辑
	return nil
}
