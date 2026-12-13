package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter" // New import

	"snippetbox.alexedwards.net/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {

	// 由于 httprouter 会精确匹配 “/” 路径，
	// 我们现在可以从该处理程序中移除对 r.URL.Path != "/" 的手动检查。
	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplateData(r)
	data.Snippets = snippets

	app.render(w, http.StatusOK, "home.tmpl", data)
}
func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	//当 httprouter 解析请求时，任何命名参数的值都会存储在请求上下文中。
	// 我们将在本书后面详细讨论请求上下文，但目前只需知道，
	// 您可以使用 ParamsFromContext() 函数来获取一个包含这些参数名称和值的切片，如下所示：

	params := httprouter.ParamsFromContext(r.Context())

	//当 httprouter 解析请求时，任何命名参数的值都会存储在请求上下文中。
	// 我们将在本书后面详细讨论请求上下文，但目前只需知道，
	// 您可以使用 ParamsFromContext() 函数来获取一个包含这些参数名称和值的切片，如下所示：
	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	data := app.newTemplateData(r)
	data.Snippet = snippet

	app.render(w, http.StatusOK, "view.tmpl", data)
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	// 首先，我们调用 r.ParseForm()，它会把 POST 请求体中的所有数据添加到 r.PostForm 映射中。
	// 这对于 PUT 和 PATCH 请求也同样有效。如果出现任何错误，
	// 我们会使用 app.ClientError() 辅助函数向用户发送一个 400 Bad Request（错误请求）响应。
	err := r.ParseForm()
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 使用 r.PostForm.Get() 方法从 r.PostForm 映射中获取标题和内容
	title := r.PostForm.Get("title")
	content := r.PostForm.Get("content")

	// r.PostForm.Get() 方法总是将表单数据作为字符串（*string*）返回。
	// 然而，我们期望 expires 的值是一个数字，并且希望在 Go 代码中将其表示为整数（integer）。
	// 因此，我们需要使用 strconv.Atoi() 手动将表单数据转换为整数，
	// 如果转换失败，我们会发送一个 400 Bad Request 响应。
	expires, err := strconv.Atoi(r.PostForm.Get("expires"))
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)

	app.render(w, http.StatusOK, "create.tmpl", data)
}
