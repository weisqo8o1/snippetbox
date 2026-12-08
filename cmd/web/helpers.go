package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

// serverError 辅助函数会将错误信息和堆栈跟踪写入 errorLog，
// 然后向用户发送一条通用的 500 内部服务器错误响应。
func (app *application) serverError(w http.ResponseWriter, err error) {
	trace := fmt.Sprintf("%s\n%s", err.Error(), debug.Stack())
	app.errorLog.Output(2, trace)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// clientError 辅助函数会向用户发送特定的状态码及相应的描述
// 。我们将在本书后面的部分使用它，以便在用户发送的请求出现问题时，返回类似 400 “Bad Request” 的响应。
func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

// 为保持一致，我们还将实现一个 notFound 辅助函数。这只是一个clientError 的便捷封装，用于向用户发送 404 Not Found 响应。
func (app *application) notFound(w http.ResponseWriter) {
	app.clientError(w, http.StatusNotFound)
}

func (app *application) render(w http.ResponseWriter, status int, page string, data *templateData) {
	//根据页面名称（如 'home.tmpl'）从缓存中获取相应的模板集。
	// 如果缓存中不存在具有所提供名称的条目，则创建一个新的错误，
	// 并调用我们之前定义的 serverError() 辅助方法后返回。

	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		app.serverError(w, err)
		return
	}

	// 输出提供的 HTTP 状态码（'200 OK'、'400 Bad Request' 等）
	w.WriteHeader(status)

	// 执行模板集并写入响应体。同样，如果出现任何错误，我们将调用 serverError() 辅助函数
	err := ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		app.serverError(w, err)
	}
}
