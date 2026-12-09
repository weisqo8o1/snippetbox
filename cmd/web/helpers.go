package main

import (
	"bytes"
	"fmt"
	"net/http"
	"runtime/debug"

	"time" // 新引入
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
	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		app.serverError(w, err)
		return
	}
	// 初始化一个新的缓冲区。
	buf := new(bytes.Buffer)

	// 将模板写入缓冲区，而不是直接写入http.ResponseWriter。
	// 如果发生错误，调用我们的 serverError() 辅助函数 ，然后返回。
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.serverError(w, err)
		return
	}

	//如果模板已成功写入缓冲区且未出现任何错误，我们就可以放心地将 HTTP 状态码写入 http.ResponseWriter。
	w.WriteHeader(status)

	// 将缓冲区的内容写入 http.ResponseWriter。注意：此处是另一个我们将
	// http.ResponseWriter 传递给一个接受 io.Writer 参数的函数的场景。
	buf.WriteTo(w)
}

// 创建一个 newTemplateData() 辅助函数，它返回一个指向 templateData结构体的指针，
// 并用当前年份对其进行初始化。请注意，目前我们尚未在此处使用*http.Request 参数，
func (app *application) newTemplateData(r *http.Request) *templateData {
	return &templateData{
		CurrentYear: time.Now().Year(),
	}
}
