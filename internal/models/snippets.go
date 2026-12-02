package models

import (
	"database/sql"
	"time"
)

// 定义一个 Snippet 类型，用于保存单个代码片段的数据。请注意，
// 该结构体的字段与我们的 MySQL snippets 表中的字段一一对应？
type Snippet struct {
	ID      int
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

type SnippetModel struct {
	DB *sql.DB
}

func (m *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	// 编写我们要执行的 SQL 语句。为了便于阅读，我将其分成了两行
	// （这也是为什么它用反引号而不是普通的双引号括起来的原因）。
	stmt := `INSERT INTO snippets (title, content, created, expires)
	VALUES(?, ?, UTC_TIMESTAMP(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? DAY))`

	// 使用嵌入式连接池上的 Exec() 方法执行该语句。第一个参数是 SQL 语句，
	// 后面依次是占位符参数的 title、content 和 expiry 值。
	// 此方法返回一个 sql.Result 类型，其中包含有关语句执行结果的一些基本信息。
	result, err := m.DB.Exec(stmt, title, content, expires)
	if err != nil {
		return 0, err
	}

	// 使用结果对象的 LastInsertId() 方法，
	// 获取我们刚刚插入到 snippets 表中的记录的 ID。
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	// 返回的 ID 类型为 int64，因此我们在返回前将其转换为 int 类型 。
	return int(id), nil
}

// 这将根据其 ID 返回特定的代码片段。
func (m *SnippetModel) Get(id int) (*Snippet, error) {
	return nil, nil
}

// 这将返回最近创建的 10 个代码片段。
func (m *SnippetModel) Latest() ([]*Snippet, error) {
	return nil, nil
}
