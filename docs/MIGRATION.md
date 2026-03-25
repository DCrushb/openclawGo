# TypeScript → Go 迁移指南

## 概述

本文档提供了从 OpenClaw TypeScript 版本迁移到 Go 版本的详细指南。

## 架构映射

| TypeScript | Go | 说明 |
|------------|-----|------|
| `src/runtime.ts` | `internal/runtime/` | 运行时核心 |
| `src/agents/` | `internal/agents/` | Agent 系统 |
| `src/channels/` | `internal/channels/` | 通道系统 |
| `src/config/` | `internal/config/` | 配置管理 |
| `src/memory/` | `internal/memory/` | 记忆系统 |
| `src/context-engine/` | `internal/context/` | 上下文引擎 |
| `src/terminal/` + `src/tui/` | `internal/tui/` | 终端 UI |
| `src/extensions/` | `internal/extensions/` | 扩展系统 |

## 语言特性映射

### 1. 类型系统

#### TypeScript
```typescript
interface Message {
  id: string;
  content: string;
  timestamp: Date;
}
```

#### Go
```go
type Message struct {
  ID        string    `json:"id"`
  Content   string    `json:"content"`
  Timestamp time.Time `json:"timestamp"`
}
```

### 2. 异步操作

#### TypeScript
```typescript
async function processMessage(msg: Message): Promise<Response> {
  const result = await agent.process(msg);
  return result;
}
```

#### Go
```go
func ProcessMessage(ctx context.Context, msg *Message) (*Response, error) {
  result, err := agent.Process(ctx, msg)
  if err != nil {
    return nil, err
  }
  return result, nil
}
```

### 3. 错误处理

#### TypeScript
```typescript
try {
  await doSomething();
} catch (error) {
  console.error('Error:', error);
}
```

#### Go
```go
if err := doSomething(); err != nil {
  log.Error("Failed to do something", zap.Error(err))
  return err
}
```

### 4. 集合操作

#### TypeScript
```typescript
// Map
const map = new Map<string, any>();
map.set('key', value);

// Filter
const filtered = items.filter(item => item.active);
```

#### Go
```go
// Map
m := make(map[string]any{})
m["key"] = value

// Filter
filtered := make([]Item, 0)
for _, item := range items {
  if item.Active {
    filtered = append(filtered, item)
  }
}
```

### 5. JSON 处理

#### TypeScript
```typescript
const obj = JSON.parse(jsonString);
const str = JSON.stringify(obj);
```

#### Go
```go
var obj MyType
if err := json.Unmarshal([]byte(jsonString), &obj); err != nil {
  return err
}

bytes, err := json.Marshal(obj)
if err != nil {
  return err
}
str := string(bytes)
```

## 核心模块迁移

### 1. Runtime 模块

**TypeScript (`src/runtime.ts`):**
- 主循环和事件分发
- 进程管理
- 信号处理

**Go (`internal/runtime/runtime.go`):**
- 使用 goroutine 实现并发
- context 用于生命周期管理
- channel 用于消息传递

**关键差异：**
- Go 版本使用 `context.Context` 而非 Promise 链
- 使用 channel 替代 EventEmitter
- 并发模型更简单，无需显式 async/await

### 2. Agent 系统

**TypeScript (`src/agents/`):**
- 基于类的 Agent 实现
- 技能和工具管理
- 状态机

**Go (`internal/agents/`):**
- 基于接口和结构体
- 注册表模式管理技能/工具
- 使用 mutex 保证线程安全

**迁移要点：**
- 将 class 转换为 struct + 方法
- 使用接口定义行为契约
- 使用 sync.RWMutex 保护共享状态

### 3. 通道系统

**TypeScript (`src/channels/`):**
- 平台适配器（Discord, Telegram 等）
- 消息路由器
- 会话管理

**Go (`internal/channels channels/`):**
- Transport 接口定义平台行为
- Router 实现消息分发
- 并发安全的会话管理

**迁移要点：**
- 将平台特定的 SDK 封装在各自的包中
- 使用 goroutine 处理消息接收
- channel 用于平台和核心之间的通信

### 4. 配置管理

**TypeScript:**
- 使用 `config` 库
- JSON 配置文件

**Go:**
- 使用 viper
- 支持 YAML/JSON/TOML

**迁移要点：**
- 配置结构体需要明确的类型标签
- 使用 `yaml` tag 映射配置字段

### 5. 记忆系统

**TypeScript:**
- 内存 + 持久化
- 向量搜索

**Go:**
- Store 接口定义存储行为
- 多种实现（memory, SQLite, Postgres, Redis）

**迁移要点：**
- 使用接口抽象存储后端
- context 用于超时控制
- 连接池管理

## 性能考虑

### Go 版本的优势

1. **并发性能**
   - Goroutine 比轻量级线程更高效
   - Channel 提供无锁通信

2. **内存效率**
   - 更紧凑的内存布局
   - 无 GC 暂停（相比 Node.js）

3. **启动速度**
   - 编译后的二进制文件启动快
   - 无需运行时解析

### 需要注意的地方

1. **JSON 反序列化**
   - Go 的 json 包比慢于 V8
   - 考虑使用 `json-iterator/go` 或 `ffjson`

2. **字符串处理**
   - Go 字符串不可变
   - 频繁拼接使用 `strings.Builder`

3. **HTTP 客户端**
   - 使用连接池
   - 设置合理的超时

## 迁移步骤

### 阶段 1: 核心基础 (1-2 周)
- [ ] 配置管理
- [ ] 日志系统
- [ ] 错误处理
- [ ] 基础数据模型

### 阶段 2: Runtime 核心 (2-3 周)
- [ ] Runtime 主循环
- [ ] 上下文管理
- [ ] 生命周期管理

### 阶段 3: Agent 系统 (3-4 周)
- [ ] Dispatcher
- [ ] Runner
- [ ] 技能系统
- [ ] 工具系统

### 阶段 4: 通道系统 (4-5 周)
- [ ] Router
- [ ] Transport 接口
- [ ] Discord 平台
- [ ] Telegram 平台

### 阶段 5: 存储系统 (2-3 周)
- [ ] 内存存储
- [ ] SQLite 存储
- [ ] 向量搜索集成

### 阶段 6: 平台集成 (持续)
- [ ] Slack
- [ ] WhatsApp
- [ ] 其他平台

## 测试策略

### 单元测试
- 每个模块有对应的 `_test.go` 文件
- 使用 testify 库进行断言

### 集成测试
- 端到端测试关键流程
- 模拟平台和 LLM 调用

### 基准测试
- 对比 TypeScript 和 Go 版本性能
- 关注消息处理吞吐量

## 参考资料

- [Go 官方文档](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Testify](https://github.com/stretchr/testify)
