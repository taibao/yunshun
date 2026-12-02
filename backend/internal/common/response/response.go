// Package response 提供统一响应结构：code / message / data / errors / traceId。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
)

// Body 是统一响应体。
type Body struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    any               `json:"data"`
	Errors  []errs.FieldError `json:"errors,omitempty"`
	TraceID string            `json:"traceId"`
}

// PageResult 是统一分页结构。
type PageResult[T any] struct {
	Items    []T   `json:"items"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}

// NewPage 构造分页结构，保证 items 不为 null。
func NewPage[T any](items []T, page, pageSize int, total int64) PageResult[T] {
	if items == nil {
		items = make([]T, 0)
	}
	return PageResult[T]{Items: items, Page: page, PageSize: pageSize, Total: total}
}

// OK 返回 HTTP 200 + 业务成功。
func OK(c *gin.Context, data any) {
	write(c, http.StatusOK, data)
}

// Created 返回 HTTP 201 + 业务成功。
func Created(c *gin.Context, data any) {
	write(c, http.StatusCreated, data)
}

// NoContentData 用于无返回数据的成功响应。
func NoContentData(c *gin.Context) {
	write(c, http.StatusOK, nil)
}

// Fail 按业务错误写响应。
func Fail(c *gin.Context, err error) {
	appErr := errs.From(err)
	body := Body{
		Code:    appErr.Code,
		Message: appErr.Message,
		Data:    nil,
		Errors:  appErr.Fields,
		TraceID: traceID(c),
	}
	c.AbortWithStatusJSON(appErr.Status, body)
}

// Validation 返回字段级校验错误。
func Validation(c *gin.Context, fields ...errs.FieldError) {
	Fail(c, errs.ErrInvalidParam.WithFields(fields...))
}

func write(c *gin.Context, status int, data any) {
	c.JSON(status, Body{
		Code:    errs.CodeOK,
		Message: "success",
		Data:    data,
		TraceID: traceID(c),
	})
}

func traceID(c *gin.Context) string {
	if v, ok := c.Get(ctxkeys.TraceID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
