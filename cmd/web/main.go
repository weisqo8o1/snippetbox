package main

import (
	"database/sql" // 新 import
	"flag"         // 新import
	"log"
	"net/http"
	"os" // 新 import

	// 导入我们刚刚创建的 models 包。你需要在前面加上你在第 02.01 章（项目设置与模块创建）中配置的模块路径，
	// 使导入语句看起来像这样：“{your-module-path}/internal/models”。如果你不记得使用了哪个模块路径，
	// 可以在 go.mod 文件的顶部找到它。
	"snippetbox.alexedwards.net/internal/models"

	_ "github.com/go-sql-driver/mysql" // 新 import
)

// 定义一个应用结构体，用于存放整个 Web 应用的依赖项。
// 目前我们仅包含两个自定义日志记录器的字段，
// 但随着开发的推进，我们还会向其中添加更多内容。
type application struct {
	errorLog *log.Logger
	infoLog  *log.Logger
	snippets *models.SnippetModel
}

func main() {

	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "web:pass@/snippetbox?parseTime=true", "MySQL data source name")
	flag.Parse()
	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)
	db, err := openDB(*dsn)
	if err != nil {
		errorLog.Fatal(err)
	}
	defer db.Close()

	// 初始化一个 models.SnippetModel 实例，并将其添加到应用程序的依赖项中。
	app := &application{
		errorLog: errorLog,
		infoLog:  infoLog,
		snippets: &models.SnippetModel{DB: db},
	}
	srv := &http.Server{
		Addr:     *addr,
		ErrorLog: errorLog,
		Handler:  app.routes(),
	}
	infoLog.Printf("Starting server on %s", *addr)
	err = srv.ListenAndServe()
	errorLog.Fatal(err)
}

// openDB() 函数封装了 sql.Open()，并为给定的 DSN 返回一个 sql.DB 连接池。
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
