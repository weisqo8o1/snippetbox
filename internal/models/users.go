package models

import (
	"database/sql"
	"time"

	"errors"  // 新增导入
	"strings" // 新增导入

	"github.com/go-sql-driver/mysql" // 新增导入
	"golang.org/x/crypto/bcrypt"     // 新增导入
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

func (m *UserModel) Insert(name, email, password string) error {
	// 为明文密码创建 bcrypt 哈希。
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}

	stmt := `INSERT INTO users (name, email, hashed_password, created)
	VALUES(?, ?, ?, UTC_TIMESTAMP())`

	// 使用 Exec() 方法将用户详细信息和哈希密码
	// 插入到 users 表中。
	_, err = m.DB.Exec(stmt, name, email, string(hashedPassword))
	if err != nil {
		// 如果这返回一个错误，我们使用 errors.As() 函数来检查
		// 该错误是否具有 *mysql.MySQLError 类型。如果是，
		// 错误将被赋值给 mySQLError 变量。然后我们可以检查
		// 该错误是否与我们的 users_uc_email 键有关，
		// 通过检查错误代码是否等于 1062 以及错误
		// 消息字符串的内容。如果是，我们返回 ErrDuplicateEmail 错误。
		var mySQLError *mysql.MySQLError
		if errors.As(err, &mySQLError) {
			if mySQLError.Number == 1062 && strings.Contains(mySQLError.Message, "users_uc_email") {
				return ErrDuplicateEmail
			}
		}
		return err
	}

	return nil
}

func (m *UserModel) Authenticate(email, password string) (int, error) {
	// 检索与给定电子邮件关联的 id 和哈希密码。如果
	// 不存在匹配的电子邮件，我们返回 ErrInvalidCredentials 错误。
	var id int
	var hashedPassword []byte

	stmt := "SELECT id, hashed_password FROM users WHERE email = ?"

	err := m.DB.QueryRow(stmt, email).Scan(&id, &hashedPassword)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidCredentials
		} else {
			return 0, err
		}
	}

	// 检查哈希密码和提供的明文密码是否匹配。
	// 如果不匹配，我们返回 ErrInvalidCredentials 错误。
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return 0, ErrInvalidCredentials
		} else {
			return 0, err
		}
	}

	// 否则，密码是正确的。返回用户 ID。
	return id, nil
}

func (m *UserModel) Exists(id int) (bool, error) {
	var exists bool

	stmt := "SELECT EXISTS(SELECT true FROM users WHERE id = ?)"

	err := m.DB.QueryRow(stmt, id).Scan(&exists)
	return exists, err
}
