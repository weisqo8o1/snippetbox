package models

import (
	"database/sql"
	"time"
)

// 定义一个新的 User 类型。注意字段名称和类型是如何与
// 数据库 "users" 表中的列对齐的？
type User struct {
	ID             int
	Name           string
	Email          string
	HashedPassword []byte
	Created        time.Time
}

// 定义一个新的 UserModel 类型，它包装了一个数据库连接池。
type UserModel struct {
	DB *sql.DB
}

// 我们将使用 Insert 方法向 "users" 表添加一条新记录。
func (m *UserModel) Insert(name, email, password string) error {
	return nil
}

// 我们将使用 Authenticate 方法验证是否存在具有所提供
// 电子邮件地址和密码的用户。如果存在，这将返回
// 相关的用户 ID。
func (m *UserModel) Authenticate(email, password string) (int, error) {
	return 0, nil
}

// 我们将使用 Exists 方法检查是否存在具有特定 ID 的用户。
func (m *UserModel) Exists(id int) (bool, error) {
	return false, nil
}
