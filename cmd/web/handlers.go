package main

import (
	"errors" //新import
	"fmt"

	//"html/template" //新 import
	"net/http"
	"strconv"

	"snippetbox.alexedwards.net/internal/models" // 新 import
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		app.notFound(w)
		return
	}
	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, err)
		return
	}
	for _, snippet := range snippets {
		fmt.Fprintf(w, "%+v\n", snippet)
	}

	// files := []string{
	// 	"./ui/html/base.tmpl",
	// 	"./ui/html/partials/nav.tmpl",
	// 	"./ui/html/pages/home.tmpl",
	// }
	// // 使用 template.ParseFiles() 函数将模板文件读取到一个
	// // 模板集中。如果发生错误，我们会记录详细的错误信息，并使用
	// // http.Error() 函数向用户发送一条通用的 500 内部服务器错误响应。
	// ts, err := template.ParseFiles(files...)
	// if err != nil {
	// 	// 由于 home 处理函数现在是 application 的一个方法，
	// 	// 它可以访问 application 的字段，包括错误日志记录器。
	// 	// 我们将把日志消息写入此处，而不是标准日志记录器。
	// 	app.serverError(w, err) // 使用 serverError() 辅助函数。
	// 	return
	// }

	// // 然后我们在模板集上调用 Execute() 方法，将模板内容写入响应体。
	// // Execute() 的最后一个参数代表我们要传入的任何动态数据，
	// // 目前我们暂且将其设为nil。
	// err = ts.ExecuteTemplate(w, "base", nil)
	// if err != nil {
	// 	// 此外，请在此处更新代码，以使用应用程序结构体中的错误记录器。
	// 	app.serverError(w, err) // 使用 serverError() 辅助函数。
	// }
}

// 将 snippetView 处理程序的签名修改为作为 *application 上的方法进行定义。
func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	// 使用 SnippetModel 对象的 Get 方法，根据 ID 获取特定记录的数据。
	// 如果未找到匹配的记录，则返回 404 未找到响应。
	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}
	// 将代码片段数据作为纯文本 HTTP 响应体写入。
	fmt.Fprintf(w, "%+v", snippet)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		app.clientError(w, http.StatusMethodNotAllowed)
		return
	}

	// 创建一些包含虚拟数据的变量。我们稍后会在构建过程中将它们移除
	title := "O snail"
	content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
	expires := 7

	// 将数据传递给 SnippetModel.Insert() 方法，并接收新记录的 ID。
	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}

	// 将用户重定向到与该代码片段相关的页面。
	http.Redirect(w, r, fmt.Sprintf("/snippet/view?id=%d", id), http.StatusSeeOther)
}
