package runtime

import (
	"context"
	"fmt"
	"sync"

	"github.com/openclaw/openclaw-go/internal/agents"
	"github.com/openclaw/openclaw-go/internal/channels"
	"github.com/openclaw/openclaw-go/internal/config"
	"github.com/openclaw/openclaw-go/internal/logger"
	"github.com/openclaw/openclaw-go/internal/memory"
	"github.com/openclaw/openclaw/openclaw-go/pkg/models"
)

// Runtime 运行时核心
type Runtime struct {
	config     *config.Config
	logger     *logger.Logger
	dispatcher *agents.Dispatcher
	router     *channels.Router
	store      memory.Store
	transports []channels.Transport
	mu         sync.RWMutex
	running    bool
	ctx        context.Context
	cancel     context.CancelFunc
}

// New 创建新的运行时实例
func New(cfg *config.Config, log *logger.Logger) (*Runtime, error) {
	ctx, cancel := context.WithCancel(context.Background())

	rt := &Runtime{
		config: cfg,
		logger: log,
		ctx:    ctx,
		cancel: cancel,
	}

	// 初始化各个组件
	if err := rt.initComponents(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize components: %w", err)
	}

	return rt, nil
}

// initComponents 初始化各个组件
func (r *Runtime) initComponents() error {
	// 初始化存储
	store, err := memory.NewStore(r.config.Memory)
	if err != nil {
		return fmt.Errorf("failed to create memory store: %w", err)
	}
	r.store = store

	// 初始化 dispatcher
	dispatcher, err := agents.NewDispatcher(r.config.Agent, r.store, r.logger)
	if err != nil {
		return fmt.Errorf("failed to create dispatcher: %w", err)
	}
	r.dispatcher = dispatcher

	// 初始化 router
	router := channels.NewRouter(r.logger)
	r.router = router

	// 初始化 transports
	r.initTransports()

	return nil
}

// initTransports 初始化传输层
func (r *Runtime) initTransports() {
	for _, channelCfg := range r.config.Channels {
		if !channelCfg.Enabled {
			continue
		}

		transport, err := channels.CreateTransport(channelCfg.Type, channelCfg.Settings, r.logger)
		if err != nil {
			r.logger.Warnf("Failed to create transport %s: %v", channelCfg.Name, err)
			continue
		}

		r.transports = append(r.transports, transport)
		r.router.RegisterTransport(transport)
	}
}

// Start 启动运行时
func (r *Runtime) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		return fmt.Errorf("runtime already running")
	}

	r.logger.Info("Starting OpenClaw runtime")

	// 启动所有 transports
	var wg sync.WaitGroup
	errChan := make(chan error, len(r.transports))

	for _, transport := range r.transports {
		wg.Add(1)
		go func(t channels.Transport) {
			defer wg.Done()
			r.logger.Infof("Starting transport: %s", t.Name())
			if err := t.Start(r.ctx); err != nil {
				r.logger.Errorf("Transport %s error: %v", t.Name(), err)
				errChan <- err
			}
		}(transport)
	}

	// 启动消息处理
	r.startMessageHandler()

	// 启动 dispatcher
	if err := r.dispatcher.Start(r.ctx); err != nil {
		return fmt.Errorf("failed to start dispatcher: %w", err)
	}

	r.running = true
	r.logger.Info("Runtime started successfully")

	// 等待所有 transports
	go func() {
		wg.Wait()
		close(errChan)
	}()

	return nil
}

// startMessageHandler 启动消息处理器
func (r *Runtime) startMessageHandler() {
	// 从所有接收消息
	for _, transport := range r.transports {
		msgChan := transport.Receive()
		go func(ch <-chan *models.Message) {
			for msg := range ch {
				if err := r.handleMessage(msg); err != nil {
					r.logger.Errorf("Failed to handle message: %v", err)
				}
			}
		}(msgChan)
	}
}

// handleMessage 处理消息
func (r *Runtime) handleMessage(msg *models.Message) error {
	r.logger.Infof("Handling message from %s", msg.From)

	// 路由消息
	if err := r.router.Route(msg); err != nil {
		return fmt.Errorf("route error: %w", err)
	}

	// 分发给 agent
	response, err := r.dispatcher.Dispatch(msg)
	if err != nil {
		return fmt.Errorf("dispatch error: %w", err)
	}

	// 发送响应
	if response != nil && response.Message != nil {
		response.Message.To = msg.From
		if err := r.router.Send(response.Message); err != nil {
			return fmt.Errorf("send error: %w", err)
		}
	}

	return nil
}

// Stop 停止运行时
func (r *Runtime) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.running {
		return nil
	}

	r.logger.Info("Stopping OpenClaw runtime")

	// 取消 context
	r.cancel()

	// 停止所有 transports
	for _, transport := range r.transports {
		r.logger.Infof("Stopping transport: %s", transport.Name())
		if err := transport.Stop(); err != nil {
			r.logger.Errorf("Failed to stop transport %s: %v", transport.Name(), err)
		}
	}

	// 停止 dispatcher
	r.dispatcher.Stop()

	// 关闭存储
	r.store.Close()

	// 同步日志
	r.logger.Sync()

	r.running = false
	r.logger.Info("Runtime stopped")

	return nil
}

// IsRunning 检查是否运行中
func (r *Runtime) IsRunning() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.running
}

// Config 获取配置
func (r *Runtime) Config() *config.Config {
	return r.config
}
