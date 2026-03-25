package agents

import (
	"context"
	"fmt"
	"sync"

	"github.com/openclaw/openclaw-go/internal/config"
	"github.com/openclaw/openclaw-go/internal/logger"
	"github.com/openclaw/openclaw-go/internal/memory"
	"github.com/openclaw/openclaw-go/pkg/models"
)

// Dispatcher Agent 分发器
type Dispatcher struct {
	runners  map[string]*Runner
	skills   *SkillRegistry
	tools    *ToolRegistry
	store    memory.Store
	config   *config.AgentConfig
	logger   *logger.Logger
	mu       sync.RWMutex
	running  bool
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewDispatcher 创建新的分发器
func NewDispatcher(cfg *config.AgentConfig, store memory.Store, log *logger.Logger) (*Dispatcher, error) {
	ctx, cancel := context.WithCancel(context.Background())

	d := &Dispatcher{
		runners: make(map[string]*Runner),
		store:   store,
		config:   cfg,
		logger:   log,
		ctx:      ctx,
		cancel:   cancel,
	}

	// 初始化技能注册表
	d.skills = NewSkillRegistry()

	// 初始化工具注册表
	d.tools = NewToolRegistry()

	// 创建默认 runner
	if cfg.DefaultProvider != "" {
		providerConfig, configExists := cfg.Providers[cfg.DefaultProvider]
		if !configExists {
			return nil, fmt.Errorf("default provider %s not found", cfg.DefaultProvider)
		}

		runner, err := NewRunner("default", providerConfig, d.tools, store, log)
		if err != nil {
			return nil, fmt.Errorf("failed to create default runner: %w", err)
		}
		d.runners["default"] = runner
	}

	// 创建其他 runners
	for name, providerConfig := range cfg.Providers {
		if name == cfg.DefaultProvider {
			continue
		}

		runner, err := NewRunner(name, providerConfig, d.tools, store, log)
		if err != nil {
			d.logger.Warnf("Failed to create runner %s: %v", name, err)
			continue
		}
		d.runners[name] = runner
	}

	return d, nil
}

// Start 启动分发器
func (d *Dispatcher) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.running {
		return nil
	}

	d.running = true
	d.logger.Info("Agent dispatcher started")

	return nil
}

// Stop 停止分发器
func (d *Dispatcher) Stop() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.running {
		return nil
	}

	d.cancel()
	d.running = false
	d.logger.Info("Agent dispatcher stopped")

	return nil
}

// Dispatch 分发消息
func (d *Dispatcher) Dispatch(msg *models.Message) (*models.Response, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if !d.running {
		return nil, fmt.Errorf("dispatcher not running")
	}

	// 获取或创建 runner
	runnerName := "default"
	if msg.AgentID != "" {
		runnerName = msg.AgentID
	}

	runner, ok := d.runners[runnerName]
	if !ok {
		runner = d.runners["default"]
		if runner == nil {
			return nil, fmt.Errorf("no available runner")
		}
	}

	// 获取会话上下文
	ctx, err := d.getContext(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to get context: %w", err)
	}

	// 执行 runner
	return runner.Run(d.ctx, msg, ctx)
}

// getContext 获取消息上下文
func (d *Dispatcher) getContext(msg *models.Message) (*models.Context, error) {
	ctx := &models.Context{
		SessionID: msg.SessionID,
		UserID:    msg.From,
		Channel:   msg.Channel,
		Metadata:  msg.Metadata,
		Variables: make(map[string]any),
	}

	// 从存储加载历史消息
	session, err := d.store.GetSession(msg.SessionID)
	if err == nil {
		ctx.Messages = session.Messages
	}

	return ctx, nil
}

// RegisterSkill 注册技能
func (d *Dispatcher) RegisterSkill(name string, skill Skill) error {
	return d.skills.Register(name, skill)
}

// RegisterTool 注册工具
func (d *Dispatcher) RegisterTool(name string, tool Tool) error {
	return d.tools.Register(name, tool)
}

// GetRunner 获取 runner
func (d *Dispatcher) GetRunner(name string) (*Runner, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	runner, ok := d.runners[name]
	return runner, ok
}

// GetRunners 获取所有 runners
func (d *Dispatcher) GetRunners() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()

	names := make([]string, 0, len(d.runners))
	for name := range d.runners {
		names = append(names, name)
	}
	return names
}
