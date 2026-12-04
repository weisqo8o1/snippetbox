package models

import (
	"database/sql"
	"errors"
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

	stmt := `SELECT id, title, content, created, expires FROM snippets
	WHERE expires > UTC_TIMESTAMP() AND id = ?`

	row := m.DB.QueryRow(stmt, id)

	s := &Snippet{}

	err := row.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoRecord
		} else {
			return nil, err
		}
	}

	return s, nil

}

// 这将返回最近创建的 10 个代码片段。
func (m *SnippetModel) Latest() ([]*Snippet, error) {
	// 编写我们要执行的 SQL 语句。
	stmt := `SELECT id, title, content, created, expires FROM snippets
	WHERE expires > UTC_TIMESTAMP() ORDER BY id DESC LIMIT 10`

	// 使用连接池上的 Query() 方法来执行我们的 SQL 语句。
	// 这将返回一个 sql.Rows 结果集，其中包含我们查询的结果。
	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}

	// 我们将 defer rows.Close() 放在最后，以确保 sql.Rows
	// 结果集在 Latest() 方法返回之前始终被正确关闭。
	// 这条 defer 语句应当放在你检查 Query() 方法是否出错之后。
	// 否则，如果 Query() 返回错误，尝试关闭一个 nil 结果集时就会引发 panic。
	defer rows.Close()

	// 初始化一个空切片，用于存放 Snippet 结构体。
	snippets := []*Snippet{}

	//使用 rows.Next 遍历结果集中的各行。这会将第一行（以及随后每一行）准备好，
	// 以便通过rows.Scan() 方法进行处理。如果已完成对所有行的遍历，
	// 结果集将自动关闭并释放底层的数据库连接。
	for rows.Next() {
		// 创建一个指向新分配的、已清零的 Snippet 结构体的指针。
		s := &Snippet{}

		// 使用 rows.Scan() 将该行中各字段的值复制到我们创建的新 Snippet 对象中。
		// 同样，row.Scan() 的参数必须是指向目标位置的指针，
		// 且参数个数必须与语句返回的列数完全一致。
		err = rows.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
		if err != nil {
			return nil, err
		}
		// 将其追加到代码片段切片中。
		snippets = append(snippets, s)

	}

	// 当 rows.Next() 循环执行完毕后，我们调用 rows.Err()
	// 来获取迭代过程中遇到的任何错误。
	// 务必调用此方法——不要假定整个结果集都已成功遍历。
	if err = rows.Err(); err != nil {
		return nil, err
	}

	// 如果一切正常，则返回 Snippets 切片。
	return snippets, nil
}
