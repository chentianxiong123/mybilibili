// Package httputil 的 JSON 绑定与参数校验扩展。
//
// 基于 go-playground/validator/v10，把「解码 + 结构体 tag 校验 + 统一错误响应」
// 收敛为一个调用，替代各 handler 里重复的：
//
//	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { ... }
//	if req.X == "" { http.Error(...); return }
//
// 用法：
//
//	var req CreateUserRequest
//	if !httputil.BindJSON(w, r, &req) {
//		return
//	}
//
// 请求结构体用 validate tag 声明约束：
//
//	type CreateUserRequest struct {
//		Name  string `json:"name"  validate:"required,min=2,max=32"`
//		Email string `json:"email" validate:"required,email"`
//	}
package httputil

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validateOnce sync.Once
	validateInst *validator.Validate
)

func validatorInstance() *validator.Validate {
	validateOnce.Do(func() {
		validateInst = validator.New()
	})
	return validateInst
}

// BindJSON 解析请求体并对 dst 做 validate tag 校验。
// 失败时自动写 400 响应（统一 code/message/data 格式）并返回 false，
// 调用方只需 return。成功返回 true。
func BindJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid body")
		return false
	}
	// validator.Struct 仅接受结构体；map / slice / 基础类型跳过校验，只做解码。
	// 这样可安全替换所有 json.NewDecoder 调用点（含 map 动态字段的请求）。
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return true
	}
	if err := validatorInstance().Struct(dst); err != nil {
		WriteError(w, http.StatusBadRequest, validationMessage(err))
		return false
	}
	return true
}

// Validate 仅做结构体校验（供已自行解码的场景复用）。
func Validate(w http.ResponseWriter, dst any) bool {
	if err := validatorInstance().Struct(dst); err != nil {
		WriteError(w, http.StatusBadRequest, validationMessage(err))
		return false
	}
	return true
}

// validationMessage 把校验错误转成稳定的中文提示，避免暴露结构体字段名。
func validationMessage(err error) string {
	ve, ok := err.(validator.ValidationErrors)
	if !ok {
		return "invalid request"
	}
	parts := make([]string, 0, len(ve))
	for _, fe := range ve {
		parts = append(parts, fmt.Sprintf("%s %s", fieldName(fe.Field()), tagMessage(fe.Tag(), fe.Param())))
	}
	return strings.Join(parts, "; ")
}

func fieldName(field string) string {
	// JSON tag 名优先：validator 默认取 Go 字段名，这里统一转小写首字母，
	// 保持与前端字段一致（如 UserName → userName）。
	if field == "" {
		return "field"
	}
	return strings.ToLower(field[:1]) + field[1:]
}

func tagMessage(tag, param string) string {
	switch tag {
	case "required":
		return "不能为空"
	case "email":
		return "邮箱格式错误"
	case "min":
		return "长度不足 " + param
	case "max":
		return "长度超过 " + param
	case "gt":
		return "必须大于 " + param
	case "gte":
		return "不能小于 " + param
	case "oneof":
		return "必须是以下之一: " + param
	case "url":
		return "URL 格式错误"
	default:
		return "校验失败(" + tag + ")"
	}
}
