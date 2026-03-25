package models

import "time"

// MessageType 消息类型
type MessageType string

const (
	MessageTypeText     MessageType = "text"
	MessageTypeImage    MessageType = "image"
	MessageTypeAudio    MessageType = "audio"
	MessageTypeVideo    MessageType = "video"
	MessageTypeFile     MessageType = "file"
	MessageTypeSystem   MessageType = "system"
	MessageTypeError    MessageType = "error"
	MessageTypeToolCall MessageType = "tool_call"
	MessageTypeToolResult MessageType = "tool_result"
)

// Message 消息结构
type Message struct {
	ID          string            `json:"id"`
	Type        MessageType      `json:"type"`
	Content     string            `json:"content"`
	From        string            `json:"from"`           // 发送者 ID
	To          string            `json:"to"`             // 接收者 ID
	Channel     string            `json:"channel"`        // 通道 ID
	SessionID   string            `json:"session_id"`     // 会话 ID
	Timestamp   time.Time         `json:"timestamp"`
	Metadata    map[string]string  `json:"metadata,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`

	// Agent 相关字段
	AgentID     string   `json:"agent_id,omitempty"`
	TokensUsed  int      `json:"tokens_used,omitempty"`
	Model       string   `json:"model,omitempty"`
	ToolCalls   []ToolCall `json:"tool_calls,omitempty"`

	// 错误信息（如果消息类型是 error）
	Error       string   `json:"error,omitempty"`
}

// Attachment 附件
type Attachment struct {
	Type     string `json:"type"`      // image, file, etc.
	Name     string `json:"name"`
	URL      string `json:"url"`
	Size     int64  `json:"size,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}

// ToolCall 工具调用
type ToolCall struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
	Result   string                 `json:"result,omitempty"`
	Status   string                 `json:"status"` // pending, success, failed
}

// Response 响应
type Response struct {
	Message    *Message   `json:"message"`
	FinishReason string   `json:"finish_reason"` // stop, length, error, tool_calls
	Usage      Usage      `json:"usage,omitempty"`
}

// Usage 使用统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewMessage 创建新消息
func NewMessage(msgType MessageType, content string) *Message {
	return &Message{
		ID:        generateID(),
		Type:      msgType,
		Content:   content,
		Timestamp: time.Now(),
		Metadata:  make(map[string]string),
	}
}

func generateID() string {
	// 简单实现，实际应该使用更好的 ID 生成器
	return "msg_" + time.Now().Format("20060102150405")
}
