package main

import (
	"net/http"

	"github.com/justinas/alice" // 新 import
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/snippet/view", app.snippetView)
	mux.HandleFunc("/snippet/create", app.snippetCreate)

	// 创建一个包含我们“标准”中间件的中间件链该链将用于处理应用程序接收到的每一个请求。
	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)

	// 返回 “标准” 中间件链，后接 servemux。
	return standard.Then(mux)
}
