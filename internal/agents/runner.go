package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/openclaw/openclaw-go/internal/config"
	"github.com/openclaw/openclaw-go/internal/logger"
	"github.com/openclaw/openclaw-go/internal/memory"
	"github.com/openclaw/openclaw-go/pkg/models"
)

// Runner Agent 执行器
type
 struct {
	name     string
	provider *LLMProvider
	tools    *ToolRegistry
	skills   *SkillRegistry
	store    memory.Store
	logger   *logger.Logger
	stats    *models.AgentStats
	mu       sync.RWMutex
}

// LLMProvider LLM
type LLMProvider interface {
	Chat(ctx context.Context, messages []*models.Message) (*models.Response, error)
}

// NewRunner 创建新的 runner
func NewRunner(name string, providerConfig config.ProviderConfig, tools *ToolRegistry, store memory.Store, log *logger.Logger) (*Runner, error) {
	// TODO: 根据配置创建 provider
	provider, err := createProvider(providerConfig)
	if err != nil {
		return nil, err
	}

	return &Runner{
		name:     name,
		provider: provider,
		tools:    tools,
		store:    store,
		logger:   log.With(fmt.Sprintf("runner=%s", name)),
		stats: &models.AgentStats{
			LastActiveAt: time.Now(),
		},
	}, nil
}

// createProvider 创建 LLM provider
func createProvider(cfg config.ProviderConfig) (*LLMProvider, error) {
	// TODO: 根据类型创建不同的 provider
	// 例如：anthropic, openai, 等
	return nil, fmt.Errorf("provider not implemented yet")
}

// Run 执行 agent
func (r *Runner) Run(ctx context.Context, msg *models.Message, context *models.Context) (*models.Response, error) {
	startTime := time.Now()

	r.logger.Infof("Running agent %s for message from %s", r.name, msg.From)

	// 添加用户消息到上下文
	context.Messages = append(context.Messages, msg)

	// 准备 LLM 消息
	messages := r.prepareMessages(context)

	// 调用 LLM
	response, err := r.provider.Chat(ctx, messages)
	if err != nil {
		r.updateStats(0, 1, time.Since(startTime))
		return nil, fmt.Errorf("LLM call failed: %w", err)
	}

	// 处理工具调用
	if response != nil && response.Message != nil {
		for i := range response.Message.ToolCalls {
			if err := r.executeToolCall(ctx, &response.Message.ToolCalls[i], context); err != nil {
				r.logger.Errorf("Tool call failed: %v", err)
				response.Message.ToolCalls[i].Status = "failed"
				response.Message.ToolCalls[i].Result = err.Error()
			} else {
				response.Message.ToolCalls[i].Status = "success"
			}
		}
	}

	// 更新存储
	if err := r.updateStore(context); err != nil {
		r.logger.Errorf("Failed to update store: %v", err)
	}

	// 更新统计
	tokensUsed := 0
	if response.Usage.TotalTokens > 0 {
		tokensUsed = response.Usage.TotalTokens
	}
	r.updateStats(tokensUsed, 0, time.Since(startTime))

	return response, nil
}

// prepareMessages 准备 LLM 消息
func (r *Runner) prepareMessages(ctx *models.Context) []*models.Message {
	// TODO: 根据上下文构建消息列表
	// 包括系统提示词、历史消息等
	return ctx.Messages
}

// executeToolCall 执行工具调用
func (r *Runner) executeToolCall(ctx context.Context, toolCall *models.ToolCall, context *models.Context) error {
	tool, ok := r.tools.Get(toolCall.Name)
	if !ok {
		return fmt.Errorf("tool not found: %s", toolCall.Name)
	}

	result, err := tool.Execute(ctx, toolCall.Arguments)
	if err != nil {
		return err
	}

	// 将结果转换为字符串
	toolCall.Result = fmt.Sprintf("%v", result)
	return nil
}

// updateStore 更新存储
func (r *Runner) updateStore(context *models.Context) error {
	session := &memory.Session{
		ID:        context.SessionID,
		Messages:  context.Messages,
		UpdatedAt: time.Now(),
	}
	return r.store.UpdateSession(session)
}

// updateStats 更新统计信息
func (r *Runner) updateStats(tokensUsed int, errors int, latency time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stats.TotalMessages++
	r.stats.TotalTokens += int64(tokensUsed)
	r.stats.TotalErrors += int64(errors)

	// 更新平均延迟
	if r.stats.TotalMessages == 1 {
		r.stats.AverageLatency = float64(latency.Milliseconds())
	} else {
		// 简单的移动平均
		r.stats.AverageLatency = (r.stats.AverageLatency*float64(r.stats.TotalMessages-1) +
			float64(latency.Milliseconds())) / float64(r.stats.TotalMessages)
	}

	r.stats.LastActiveAt = time.Now()
}

// Stats 获取统计信息
func (r *Runner) Stats() *models.AgentStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return &models.AgentStats{
		TotalMessages:  r.stats.TotalMessages,
		TotalTokens:    r.stats.TotalTokens,
		TotalErrors:    r.stats.TotalErrors,
		AverageLatency: r.stats.AverageLatency,
		LastActiveAt:   r.stats.LastActiveAt,
	}
}

// Name 获取 runner 名称
func (r *Runner) Name() string {
	return r.name
}
