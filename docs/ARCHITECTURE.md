# OpenClaw Go 版本架构设计

## 架构概览

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI / Web UI                          │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Runtime Core                             │
│  ┌─────────────┬─────────────┬─────────────┬──────────────┐ │
│  │   Config    │   Logger    │  Security   │   Context    │ │
│  └─────────────┴─────────────┴─────────────┴──────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│     Agents      │  │     Channels    │  │    Extensions   │
│  ┌───────────┐  │  │  ┌───────────┐  │  │  ┌───────────┐  │
│  │ Dispatcher│  │  │  │  Router   │  │  │  │  Plugin   │  │
│  │ Runner    │  │  │  │ Transport │  │  │  │  Manager  │  │
│  │ Skills    │  │  │  │  Session  │  │  │  └───────────┘  │
│  └───────────┘  │  │  └───────────┘  │  └─────────────────┘
│  ┌───────────┐  │  │  ┌───────────┐  │                   │
│  │   Tools   │  │  │  │ Platform  │  │                   │
│  └───────────┘  │  │  │  Integr.  │  │                   │
└─────────────────┘  │  └───────────┘  │                   │
                     └─────────────────┘                   │
                              │                              │
                              ▼                              ▼
                    ┌─────────────────────────────┐
                    │       Memory Store         │
                    │  ┌───────────────┐         │
                    │  │  Context      │         │
                    │  │  Sessions     │         │
                    │  │  Long-term     │         │
                    │  └───────────────┘         │
                    └─────────────────────────────┘
```

## 目录结构

```
openclaw-go/
├── cmd/                    # 主程序入口
│   └── openclaw/          # 命令行工具入口
│
├── internal/               # 内部实现（不可外部导入）
│   ├── runtime/           # 运行时核心
│   ├── agents/            # Agent 系统
│   │   ├── dispatcher/    # 消息分发
│   │   ├── runner/        # 执行器
│   │   ├── skills/        # 技能系统
│   │   └── tools/         # 工具管理
│   ├── channels/          # 通道系统
│   │   ├── router/        # 消息路由
│   │   ├── transport/     # 传输层
│   │   └── platforms/     # 平台集成
│   │       ├── discord/
│   │       ├── telegram/
│   │       ├── slack/
│   │       └── whatsapp/
│   ├── config/            # 配置管理
│   ├── sessions/          # 会话管理
│   ├── context/           # 上下文引擎
│   ├── memory/            # 记忆系统
│   ├── utils/             # 工具函数
│   ├── tui/               # 文本用户界面
│   ├── extensions/        # 扩展系统
│   ├── cli/               # CLI 实现
│   ├── domain/            # 领域模型
│   ├── security/          # 安全模块
│   ├── logger/            # 日志系统
│   ├── transport/         # 通用传输
│   └── media/             # 媒体处理
│
├── pkg/                   # 可公共使用的包
│   ├── api/               # API 定义
│   ├── models/            # 数据模型
│   └── errors/            # 错误定义
│
├── web/                   # Web UI 静态资源
├── scripts/               # 开发脚本
├── test/                  # 测试数据和工具
└── docs/                  # 文档
```

## 核心模块说明

### 1. Runtime (运行时核心)

负责整个系统的生命周期管理。

```go
// internal/runtime/runtime.go
type Runtime struct {
    config    *config.Config
    logger    *logger.Logger
    dispatcher *agents.Dispatcher
    router    *channels.Router
    memory    *memory.Store
    // ...
}

func (r *Runtime) Start() error
func (r *Runtime) Stop() error
func (r *Runtime) Run(ctx context.Context) error
```

### 2. Agents (Agent 系统)

管理和执行 AI Agent。

```go
// internal/agents/dispatcher.go
type Dispatcher struct {
    runners map[string]*Runner
    skills  *skill.Registry
}

func (d *Dispatcher) Dispatch(msg *Message) (*Response, error)

// internal/agents/runner.go
type Runner struct {
    provider LLMProvider
    tools    *tool.Registry
    memory   *memory.Store
}

func (r *Runner) Run(ctx context.Context, prompt string) (*Response, error)

// internal/agents/skills/registry.go
type Registry struct {
    skills map[string]Skill
}

func (r *Registry) Register(name string, skill Skill) error
func (r *Registry) Execute(name string, args ...string) (any, error)
```

### 3. Channels (通道系统)

处理多平台消息接入和路由。

```go
// internal/channels/router.go
type Router struct {
    transports map[string]Transport
    rules      []RoutingRule
}

func (r *Router) Route(msg *IncomingMessage) error

// internal/channels/transport/transport.go
type Transport interface {
    Name() string
    Start(ctx context.Context) error
    Stop() error
    Receive() <-chan *Message
    Send(msg *Message) error
}

// Platform 实现 Transport 接口
// internal/channels/platforms/discord/discord.go
type Discord struct {
    client *discordgo.Session
}
```

### 4. Config (配置管理)

统一的配置管理。

```go
// internal/config/config.go
type Config struct {
    Agent      AgentConfig      `yaml:"agent"`
    Channels   []ChannelConfig  `yaml:"channels"`
    Memory     MemoryConfig     `yaml:"memory"`
    Security   SecurityConfig   `yaml:"security"`
    Extensions []ExtensionConfig `yaml:"extensions"`
}

type AgentConfig struct {
    DefaultProvider string            `yaml:"default_provider"`
    Providers      map[string]ProviderConfig `yaml:"providers"`
}
```

### 5. Memory (记忆系统)

长期和短期记忆存储。

```go
// internal/memory/store.go
type Store interface {
    // 短期记忆（会话内）
    GetSession(sessionID string) (*Session, error)
    UpdateSession(session *Session) error

    // 长期记忆
    Get(key string) (any, error)
    Set(key string, value any) error
    Delete(key string) error

    // 向量搜索（语义记忆）
    Search(query string, limit int) ([]*MemoryEntry, error)
}
```

### 6. Security (安全模块)

访问控制和权限管理。

```go
// internal/security/acp.go
type AccessControl struct {
    policies []Policy
}

func (a *AccessControl) Check(ctx context.Context, action string) (bool, error)

// internal/security/secrets.go
type SecretManager interface {
    Get(key string) (string, error)
    Set(key, value string) error
}
```

## 数据流

### 消息处理流程

```
1. 用户消息 (平台平台)
   ↓
2. Transport 接收消息
   ↓
3. Router 路由到相应 Channel
   ↓
4. Dispatcher 分发给 Agent
   ↓
5. Agent 构建上下文 (Memory + Tools + Skills)
   ↓
6. Agent 调用 LLM Provider
   ↓
7. Agent 执行工具调用 (如果需要)
   ↓
8. Agent 生成响应
   ↓
9. Router 发送响应回平台
   ↓
10. 更新 Memory
```

## 技术栈选择

| 组件 | Go 库 | 说明 |
|------|-------|------|
| CLI | cobra, urfave/cli | 命令行界面 |
| Config | viper, yaml | 配置管理 |
| 日志 | zap | 结构化日志 |
| HTTP | gin, fiber | Web API |
| 数据库 | sqlx, gorm | 持久化存储 |
| 向量数据库 | qdrant-go, weaviate-go | 语义搜索 |
| Discord | bwmarrin/discordgo | Discord 集成 |
| Telegram | telemakus/telegram-bot-api | Telegram 集成 |
| WebSocket | gorilla/websocket | 实时通信 |
| 测试 | testify | 测试框架 |

## TypeScript → Go 迁移映射

| TypeScript 模块 | Go 模块 | 关键差异 |
|-----------------|---------|----------|
| `interface` | `interface` | 需要定义更明确的类型 |
| `Promise` | `channel`/`error` | 使用 goroutine 和通道 |
| `async/await` | goroutines | 并发模型不同 |
| `class` | `struct` + methods | Go 无类，使用结构体 |
| `null/undefined` | `nil` + pointers | 明确使用指针 |
| `Map` | `map` | 类似，但类型安全 |
| `JSON.parse/stringify` | `encoding/json` | 需要显式 tag |

## 并发策略

Go 版本充分利用 goroutine 实现并发：

```go
// 并发处理多个通道
func (r *Runtime) Start(ctx context.Context) error {
    var wg sync.WaitGroup
    errChan := make(chan error, len(r.transports))

    for _, t := range r.transports {
        wg.Add(1)
        go func(t Transport) {
            defer wg.Done()
            if err := t.Start(ctx); err != nil {
                errChan <- err
            }
        }(t)
    }

    // 等待所有传输或错误
    go func() {
        wg.Wait()
        close(errChan)
    }()

    return <-errChan
}
```

## 扩展性设计

### Plugin System

```go
// internal/extensions/plugin.go
type Plugin interface {
    Name() string
    Version() string
    Init(ctx context.Context, deps *Dependencies) error
    Shutdown() error
}

// internal/extensions/manager.go
type Manager struct {
    plugins map[string]Plugin
}

func (m *Manager) Load(path string) error
func (m *Manager) Unload(name string) error
```

### Skill System

```go
// internal/agents/skills/skill.go
type Skill interface {
    Name() string
    Description() string
    Execute(ctx context.Context, args ...string) (any, error)
}

// 定义新 Skill
type MySkill struct{}

func (s *MySkill) Execute(ctx context.Context, args ...string) (any, error) {
    // 技能逻辑
}
```
