package models

import (
	"errors"
)

var (
	ErrNoRecord = errors.New("models: no matching record found")

	// 添加一个新的 ErrInvalidCredentials 错误。稍后当用户
	// 尝试使用不正确的电子邮件地址或密码登录时，我们将使用它。
	ErrInvalidCredentials = errors.New("models: invalid credentials")

	// 添加一个新的 ErrDuplicateEmail 错误。稍后当用户
	// 尝试使用已被占用的电子邮件地址注册时，我们将使用它。
	ErrDuplicateEmail = errors.New("models: duplicate email")
)
