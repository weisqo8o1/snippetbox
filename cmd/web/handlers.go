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

// 添加新片段创建 handlers,目前它返回的是一个占位响应。我们稍后会更新，以显示一个 HTML 表单。
func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display the form for creating a new snippet..."))
}

// 将此处理程序重命名为 snippetCreatePost。
func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	// 现在检查请求方法是否为 POST 已经是多余的，可以删除，因为 httprouter 会自动完成这项工作。

	title := "O snail"
	content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
	expires := 7
	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}

	// 将重定向路径更新为使用新的简洁 URL 格式。
	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}
