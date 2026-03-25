package errors

import "errors"

var (
	// 通用错误
	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrInvalidInput   = errors.New("invalid input")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrInternalServer = errors.New("internal server error")

	// Agent 相关错误
	ErrAgentNotFound   = New("agent not found")
	ErrAgentBusy       = New("agent busy")
	ErrAgentTimeout    = New("agent timeout")
	ErrInvalidProvider = New("invalid provider")

	// Channel 相关错误
	ErrChannelNotFound   = New("channel not found")
	ErrTransportFailed   = New("transport failed")
	ErrMessageInvalid    = New("message invalid")

	// Memory 相关错误
	ErrMemoryNotFound  = New("memory not found")
	ErrMemoryFull      = New("memory full")

	// Security 相关错误
	ErrAccessDenied    = New("access denied")
	ErrSecretNotFound  = New("secret not found")

	// Config 相关错误
	ErrConfigNotFound  = New("config not found")
	ErrConfigInvalid   = New("Error: invalid config")
)

// Error 包装基础错误类型
type Error struct {
	code    string
	message string
	cause   error
}

func New(message string) *Error {
	return &Error{message: message}
}

func Wrap(err error, message string) *Error {
	return &Error{
		message: message,
		cause:   err,
	}
}

func (e *Error) Error() string {
	if e.cause != nil {
		return e.message + ": " + e.cause.Error()
	}
	return e.message
}

func (e *Error) Unwrap() error {
	return e.cause
}

func (e *Error) Code() string {
	return e.code
}
