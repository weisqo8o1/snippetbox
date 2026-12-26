package validator

import (
	"regexp" // 新增导入
	"strings"
	"unicode/utf8"
)

// 使用 regexp.MustCompile() 函数解析正则表达式模式，
// 用于对电子邮件地址的格式进行合理性检查。这会返回一个指向
// “已编译”的 regexp.Regexp 类型的指针，如果出错则会触发 panic。
// 在启动时解析此模式一次并存储已编译的 *regexp.Regexp
// 变量，比每次需要时重新解析模式具有更高的性能。
var EmailRX = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")

// 向结构体添加一个新的 NonFieldErrors []string 字段，我们将用它
// 来保存任何与特定表单字段无关的验证错误。
type Validator struct {
	NonFieldErrors []string
	FieldErrors    map[string]string
}

// 更新 Valid() 方法，同时检查 NonFieldErrors 切片
// 是否为空。
func (v *Validator) Valid() bool {
	return len(v.FieldErrors) == 0 && len(v.NonFieldErrors) == 0
}

// 创建一个 AddNonFieldError() 辅助函数，用于向新的
// NonFieldErrors 切片添加错误消息。
func (v *Validator) AddNonFieldError(message string) {
	v.NonFieldErrors = append(v.NonFieldErrors, message)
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

// 将 PermittedInt() 替换为泛型的 PermittedValue() 函数。如果类型为 T 的值
// 等于可变参数 permittedValues 中的某一个，则返回true。
func PermittedValue[T comparable](value T, permittedValues ...T) bool {
	for i := range permittedValues {
		if value == permittedValues[i] {
			return true
		}
	}
	return false
}

// 如果值至少包含 n 个字符，MinChars() 返回 true。
func MinChars(value string, n int) bool {
	return utf8.RuneCountInString(value) >= n
}

// 如果值与提供的已编译正则表达式模式匹配，Matches() 返回 true。
func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}
