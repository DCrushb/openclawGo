# OpenClaw Go

OpenClaw Go 是 [OpenClaw](https://github.com/openclaw/openclaw) 的 Go 语言重新实现版本。

## 简介

OpenClaw 是一个在本地运行的 AI 助手平台，支持多平台接入和完全的数据控制。

### 特点

- 🏠 **本地优先** - 在你自己的设备上运行，完全控制数据
- 🌐 **多平台支持** - 支持 Discord、Telegram、Slack 等 20+ 平台
- 🤖 **多 Agent 路由** - 智能路由消息到不同的 AI Agent
- 🎤 **语音交互** - 支持语音唤醒和对话模式
- 🧩 **可扩展** - 技能和插件系统，轻松添加新功能

## 快速开始

### 安装

```bash
# 克隆仓库
git clone https://github.com/openclaw/openclaw-go.git
cd openclaw-go

# 构建
go build -o openclaw cmd/openclaw/main.go

# 或使用 go install
go install github.com/openclaw/openclaw-go/cmd/openclaw@latest
```

### 配置

创建配置文件 `openclaw.yaml`：

```yaml
agent:
  default_provider: anthropic
  providers:
    anthropic:
      type: anthropic
      api_key: "your-api-key"
      model: "claude-3-opus-20240229"
      max_tokens: 4096
      temperature: 0.7

channels:
  - name: discord
    type: discord
    enabled: true
    settings:
      token: "your-discord-bot-token"

memory:
  type: sqlite
  path: "./openclaw.db"
  max_messages: 1000

log:
  level: info
  format: text
```

### 运行

```bash
# 验证配置
./openclaw config validate

# 显示配置
./openclaw config show

# 运行
./openclaw run
```

## 架构

```
openclaw-go/
├── cmd/                 # 主程序入口
├── internal/            # 内部实现
│   ├── runtime/         # 运行时核心
│   ├── agents/          # Agent 系统
│   ├── channels/        # 通道系统
│   ├── config/          # 配置管理
│   ├── memory/          # 记忆系统
│   └── ...
├── pkg/                 #` 可公共使用的包
├── docs/                # 文档
└── scripts/             # 开发脚本
```

详细架构说明请查看 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。

## 开发

### 运行测试

```bash
go test ./...
```

### 代码格式化

```bash
go fmt ./...
gofmt -s -w .
```

### 生成依赖

```bash
go mod tidy
```

## 迁移

如果你正在从 TypeScript 版本迁移，请查看 [docs/MIGRATION.md](docs/MIGRATION.md) 获取详细的迁移指南。

## 贡献

欢迎贡献！请提交 Issue 或 Pull Request。

## 许可证

MIT License

## 链接

- [原项目（TypeScript）](https://github.com/openclaw/openclaw)
- [架构文档](docs/ARCHITECTURE.md)
- [迁移指南](docs/MIGRATION.md)
