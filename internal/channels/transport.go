package channels

import "github.com/openclaw/openclaw-go/pkg/models"

// Transport 传输层接口
type Transport interface {
	// Name 返回传输层名称
	Name() string

	// Start 启动传输层
	Start(ctx interface{}) error

	// Stop 停止传输层
	Stop() error

	// Receive 返回接收消息的通道
	Receive() <-chan *models.Message

	// Send 发送消息
	Send(msg *models.Message) error

	// IsRunning 检查是否运行中
	IsRunning() bool
}

// BaseTransport 基础传输层实现
type BaseTransport struct {
	name    string
	running bool
	msgChan chan *models.Message
}

// NewBaseTransport 创建基础传输层
func NewBaseTransport(name string) *BaseTransport {
	return &BaseTransport{
		name:    name,
		msgChan: make(chan *models.Message, 100),
	}
}

// Name 返回名称
func (b *BaseTransport) Name() string {
	return b.name
}

// IsRunning 检查是否运行中
func (b *BaseTransport) IsRunning() bool {
	return b.running
}

// Receive 返回接收通道
func (b *BaseTransport) Receive() <-chan *models.Message {
	return b.msgChan
}

// emitMessage 发送消息到通道
func (b *BaseTransport) emitMessage(msg *models.Message) {
	select {
	case b.msgChan <- msg:
	default:
		// 通道满，丢弃消息
	}
}
