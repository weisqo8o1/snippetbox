package main

import (
	"database/sql"
	"flag"
	"fmt"
	"html/template" // New import

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"log"
	"net/http"
	"os"

	"snippetbox.alexedwards.net/internal/models"
)

// 在应用结构体中添加一个 templateCache 字段。
type application struct {
	errorLog      *log.Logger
	infoLog       *log.Logger
	snippets      *models.SnippetModel
	templateCache map[string]*template.Template
}

func main() {
	// 加载项目根目录下的 .env 文件（如果存在）。文件不存在时静默忽略，
	// 生产环境直接通过真实环境变量注入即可。
	_ = godotenv.Load()

	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "", "MySQL data source name (defaults to using SNIPPETBOX_DB_PASSWORD)")

	flag.Parse()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	if *dsn == "" {
		password := os.Getenv("SNIPPETBOX_DB_PASSWORD")
		if password == "" {
			errorLog.Fatal("SNIPPETBOX_DB_PASSWORD environment variable must be set when -dsn is not provided")
		}
		*dsn = fmt.Sprintf("web:%s@/snippetbox?parseTime=true", password)
	}

	db, err := openDB(*dsn)

	if err != nil {
		errorLog.Fatal(err)
	}

	defer db.Close()

	// 初始化新的模板缓存……
	templateCache, err := newTemplateCache()
	if err != nil {
		errorLog.Fatal(err)
	}
	// 并将其添加到应用程序依赖项中。
	app := &application{
		errorLog:      errorLog,
		infoLog:       infoLog,
		snippets:      &models.SnippetModel{DB: db},
		templateCache: templateCache,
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
