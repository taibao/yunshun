// Package errs 定义业务错误码与错误类型。
//
// HTTP 状态码与业务码的对应关系见 docs/design/04.API接口设计.md 1.4。
package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// 业务错误码（与设计文档一致）。
const (
	CodeOK = 0

	CodeInvalidParam  = 40001
	CodeMalformedBody = 40002

	CodeUnauthorized   = 40101
	CodeBadCredentials = 40102
	CodeTokenExpired   = 40103

	CodeForbidden       = 40301
	CodeAccountDisabled = 40302

	CodeNotFound = 40401

	CodeConflict              = 40901
	CodeRelatedData           = 40902
	CodeInvalidState          = 40903
	CodeInsufficientQuestions = 40904
	CodeAlreadyAnswered       = 40905
	CodeReportNotReady        = 40906

	CodeRateLimited            = 42901
	CodeInterviewQuotaExceeded = 42902

	CodeInternal = 50000

	CodeAIUnavailable      = 50301
	CodeSMSUnavailable     = 50302
	CodeStorageUnavailable = 50303
)

// FieldError 表示字段级校验错误。
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error 携带 HTTP 状态码与业务码的业务错误。
type Error struct {
	Status  int
	Code    int
	Message string
	Fields  []FieldError
	cause   error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%d %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%d %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.cause }

// New 构造业务错误。
func New(status, code int, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// WithFields 返回带字段错误的副本。
func (e *Error) WithFields(fields ...FieldError) *Error {
	cp := *e
	cp.Fields = append([]FieldError(nil), fields...)
	return &cp
}

// WithMessage 返回替换提示文案的副本。
func (e *Error) WithMessage(msg string) *Error {
	cp := *e
	cp.Message = msg
	return &cp
}

// Wrap 返回附带底层原因的副本（底层原因不返回给客户端）。
func (e *Error) Wrap(cause error) *Error {
	cp := *e
	cp.cause = cause
	return &cp
}

// From 把任意错误转换为 *Error；非业务错误统一为内部错误。
func From(err error) *Error {
	if err == nil {
		return nil
	}
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return ErrInternal.Wrap(err)
}

// 常用错误，可直接使用或通过 WithMessage/WithFields 派生。
var (
	ErrInvalidParam  = New(http.StatusBadRequest, CodeInvalidParam, "参数校验失败")
	ErrMalformedBody = New(http.StatusBadRequest, CodeMalformedBody, "请求格式错误")

	ErrUnauthorized   = New(http.StatusUnauthorized, CodeUnauthorized, "未登录或令牌无效")
	ErrBadCredentials = New(http.StatusUnauthorized, CodeBadCredentials, "账号或密码错误")
	ErrTokenExpired   = New(http.StatusUnauthorized, CodeTokenExpired, "登录已过期，请重新登录")

	ErrForbidden       = New(http.StatusForbidden, CodeForbidden, "无权限访问")
	ErrAccountDisabled = New(http.StatusForbidden, CodeAccountDisabled, "账号已被禁用")

	ErrNotFound = New(http.StatusNotFound, CodeNotFound, "资源不存在")

	ErrConflict        = New(http.StatusConflict, CodeConflict, "数据已存在")
	ErrRelatedData     = New(http.StatusConflict, CodeRelatedData, "存在关联数据，无法操作")
	ErrInvalidState    = New(http.StatusConflict, CodeInvalidState, "当前状态不允许该操作")
	ErrAlreadyAnswered = New(http.StatusConflict, CodeAlreadyAnswered, "该题已作答")

	ErrRateLimited    = New(http.StatusTooManyRequests, CodeRateLimited, "请求过于频繁，请稍后再试")
	ErrInterviewQuota = New(http.StatusTooManyRequests, CodeInterviewQuotaExceeded, "今日面试次数已用完")

	ErrInternal = New(http.StatusInternalServerError, CodeInternal, "服务器内部错误")

	ErrAIUnavailable      = New(http.StatusServiceUnavailable, CodeAIUnavailable, "AI 服务暂不可用")
	ErrSMSUnavailable     = New(http.StatusServiceUnavailable, CodeSMSUnavailable, "短信服务暂不可用")
	ErrStorageUnavailable = New(http.StatusServiceUnavailable, CodeStorageUnavailable, "对象存储暂不可用")
)
