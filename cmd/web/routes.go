package main

import "net/http"

// 更新 routes() 方法的签名，使其返回一个http.Handler 而不是 *http.ServeMux。

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/snippet/view", app.snippetView)
	mux.HandleFunc("/snippet/create", app.snippetCreate)

	// 将 servemux 作为 'next' 参数传递给 secureHeaders 中间件。
	// 由于 secureHeaders 只是一个函数，且该函数返回一个
	// http.Handler，因此我们无需执行其他操作。
	return secureHeaders(mux)
}
