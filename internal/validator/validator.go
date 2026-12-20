package validator

import (
	"strings"
	"unicode/utf8"
)

// 定义一个新的 Validator 类型，它包含一个用于表单字段的验证错误映射（map）。
type Validator struct {
	FieldErrors map[string]string
}

// 如果 FieldErrors 映射不包含任何条目，Valid() 返回 true。
func (v *Validator) Valid() bool {
	return len(v.FieldErrors) == 0
}

// AddFieldError() 向 FieldErrors 映射添加一条错误消息（前提是给定的键还没有对应的条目）。
func (v *Validator) AddFieldError(key, message string) {
	// 注意：如果映射尚未初始化，我们需要先对其进行初始化。
	if v.FieldErrors == nil {
		v.FieldErrors = make(map[string]string)
	}

	if _, exists := v.FieldErrors[key]; !exists {
		v.FieldErrors[key] = message
	}
}

// CheckField() 仅在验证检查结果不是 'ok' 时，才向 FieldErrors 映射添加错误消息。
func (v *Validator) CheckField(ok bool, key, message string) {
	if !ok {
		v.AddFieldError(key, message)
	}
}

// 如果值不是空字符串，NotBlank() 返回 true。
func NotBlank(value string) bool {
	return strings.TrimSpace(value) != ""
}

// 如果值的字符数不超过 n 个，MaxChars() 返回 true。
func MaxChars(value string, n int) bool {
	return utf8.RuneCountInString(value) <= n
}

// 如果值在允许的整数列表中，PermittedInt() 返回 true。
func PermittedInt(value int, permittedValues ...int) bool {
	for i := range permittedValues {
		if value == permittedValues[i] {
			return true
		}
	}
	return false
}
