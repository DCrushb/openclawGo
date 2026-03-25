package channels

import (
	"fmt"
	"sync"

	"github.com/openclaw/openclaw-go/internal/logger"
	"github.com/openclaw/openclaw-go/pkg/models"
)

// Router 消息路由器
type Router struct {
	transports map[string]Transport
	rules      []RoutingRule
	logger     *logger.Logger
	mu         sync.RWMutex
}

// RoutingRule 路由规则
type RoutingRule struct {
	From      string   // 来源
	To        string   // 目标
	Channels  []string // 通道白名单
	AllowList []string // 用户白名单
}

// NewRouter 创建新的路由器
func NewRouter(log *logger.Logger) *Router {
	return &Router{
		transports: make(map[string]Transport),
		logger:     log,
	}
}

// RegisterTransport 注册传输层
func (r *Router) RegisterTransport(transport Transport) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.transports[transport.Name()] = transport
	r.logger.Infof("Registered transport: %s", transport.Name())
}

// UnregisterTransport 注销传输层
func (r *Router) UnregisterTransport(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	transport, ok := r.transports[name]
	if ok {
		if err := transport.Stop(); err != nil {
			r.logger.Errorf("Failed to stop transport %s: %v", name, err)
		}
		delete(r.transports, name)
		r.logger.Infof("Unregistered transport: %s", name)
	}
}

// AddRoutingRule 添加路由规则
func (r *Router) AddRoutingRule(rule RoutingRule) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rules = append(r.rules, rule)
}

// Route 路由消息
func (r *Router) Route(msg *models.Message) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 找到对应的传输层
	transport, ok := r.transports[msg.Channel]
	if !ok {
		return fmt.Errorf("transport not found for channel: %s", msg.Channel)
	}

	// 检查路由规则
	if !r.checkRules(msg) {
		return fmt.Errorf("message not allowed by routing rules")
	}

	r.logger.Debugf("Routed message from %s via %s", msg.From, msg.Channel)
	return nil
}

// Send 发送消息
func (r *Router) Send(msg *models.Message) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transport, ok := r.transports[msg.Channel]
	if !ok {
		return fmt.Errorf("transport not found for channel: %s", msg.Channel)
	}

	if err := transport.Send(msg); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// checkRules 检查消息是否符合路由规则
func (r *Router) checkRules(msg *models.Message) bool {
	if len(r.rules) == 0 {
		return true // 没有规则则允许所有
	}

	for _, rule := range r.rules {
		if r.matchesRule(msg, rule) {
			return true
		}
	}

	return false
}

// matchesRule 检查消息是否匹配规则
func (r *Router) matchesRule(msg *models.Message, rule RoutingRule) bool {
	// 检查通道
	if len(rule.Channels) > 0 {
		found := false
		for _, ch := range rule.Channels {
			if ch == msg.Channel {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// 检查用户白名单
	if len(rule.AllowList) > 0 {
		found := false
		for _, user := range rule.AllowList {
			if user == msg.From {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// GetTransports 获取所有传输层
func (r *Router) GetTransports() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.transports))
	for name := range r.transports {
		names = append(names, name)
	}
	return names
}
