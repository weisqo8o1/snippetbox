package main

import (
	"flag" // 新import
	"log"
	"net/http"
	"os" // 新 import
)

// 定义一个应用结构体，用于存放整个 Web 应用的依赖项。
// 目前我们仅包含两个自定义日志记录器的字段，
// 但随着开发的推进，我们还会向其中添加更多内容。
type application struct {
	errorLog *log.Logger
	infoLog  *log.Logger
}

func main() {

	addr := flag.String("addr", ":4000", "HTTP network address")

	// 重要的是，我们使用 flag.Parse() 函数来解析命令行标志。
	// 它会读取命令行标志的值，并将其赋给 addr 变量。
	// 您需要在使用 addr 变量之前调用此函数，
	// 否则该变量将始终保留默认值“:4000”。如果在解析过程中遇到任何错误，
	// 应用程序将会终止。
	flag.Parse()

	//使用 log.New() 创建一个用于记录信息消息的 logger。
	// 该函数接受 // 三个参数：日志写入的目标（os.Stdout）、
	// 消息前缀字符串（INFO 后接制表符），
	// 以及用于指定要包含哪些附加信息的标志位（本地日期和时间）。请注意，标志位之间使用按位或运算符 | 进行连接。

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)

	// 创建一个用于写入错误信息的日志记录器，方式相同，但将 stderr 用作
	// 目标，并使用 log.Lshortfile 标志以包含相关的文件名和行号
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	// 初始化我们应用程序结构体的新实例，其中包含依赖项。
	app := &application{
		errorLog: errorLog,
		infoLog:  infoLog,
	}

	srv := &http.Server{
		Addr:     *addr,
		ErrorLog: errorLog,     // 将自定义错误记录器传递给服务器
		Handler:  app.routes(), //调用新的 app.routes() 方法，以获取包含我们路由的 servemux。

	}

	//请使用这两个新记录器来编写消息，而不是使用标准记录器。
	infoLog.Printf("Starting server on %s", *addr)

	err := srv.ListenAndServe()
	errorLog.Fatal(err)
}
