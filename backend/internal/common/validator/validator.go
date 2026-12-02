// Package validator 注册项目自定义校验规则，并封装 gin 绑定错误。
package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"yunshu/backend/internal/common/errs"
)

var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

// Register 注册自定义校验标签，应用启动时调用一次。
func Register() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("unexpected validator engine type")
	}

	if err := v.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
		return phoneRegexp.MatchString(fl.Field().String())
	}); err != nil {
		return err
	}

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		if name == "" {
			return field.Name
		}
		return name
	})
	return nil
}

// Fields 把 validator 错误转换为字段级错误列表。
func Fields(err error) []errs.FieldError {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}
	out := make([]errs.FieldError, 0, len(ve))
	for _, fe := range ve {
		out = append(out, errs.FieldError{
			Field:   fe.Field(),
			Message: message(fe),
		})
	}
	return out
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "不能为空"
	case "phone":
		return "手机号格式不正确"
	case "email":
		return "邮箱格式不正确"
	case "min":
		return "长度或数值小于最小值 " + fe.Param()
	case "max":
		return "长度或数值大于最大值 " + fe.Param()
	case "oneof":
		return "取值必须是 " + fe.Param() + " 之一"
	case "url":
		return "URL 格式不正确"
	default:
		return "格式不正确"
	}
}
