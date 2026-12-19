package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"strings"      // New import
	"unicode/utf8" // New import

	"github.com/julienschmidt/httprouter"

	"snippetbox.alexedwards.net/internal/models"
)

// 定义一个 snippetCreateForm 结构体，用来表示表单字段的表单数据和验证错误。
// 请注意，所有的结构体字段都被特意设置为导出状态（即首字母大写）。
// 这是因为在渲染模板时，结构体字段必须导出，才能被 html/template 包读取。
type snippetCreateForm struct {
	Title       string
	Content     string
	Expires     int
	FieldErrors map[string]string
}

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
	err := r.ParseForm()
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 像往常一样从表单中获取 expires 值。
	expires, err := strconv.Atoi(r.PostForm.Get("expires"))
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 创建一个 snippetCreateForm 结构体的实例，
	// 其中包含来自表单的值，并为任何验证错误准备一个空映射。
	form := snippetCreateForm{
		Title:       r.PostForm.Get("title"),
		Content:     r.PostForm.Get("content"),
		Expires:     expires,
		FieldErrors: map[string]string{},
	}

	//更新验证检查，使其作用于 snippetCreateForm 实例。
	if strings.TrimSpace(form.Title) == "" {
		form.FieldErrors["title"] = "This field cannot be blank"
	} else if utf8.RuneCountInString(form.Title) > 100 {
		form.FieldErrors["title"] = "This field cannot be more than 100 characters long"
	}
	if strings.TrimSpace(form.Content) == "" {
		form.FieldErrors["content"] = "This field cannot be blank"
	}
	if form.Expires != 1 && form.Expires != 7 && form.Expires != 365 {
		form.FieldErrors["expires"] = "This field must equal 1, 7 or 365"
	}

	// 如果存在任何验证错误，则重新显示 create.tmpl 模板，
	// 将 snippetCreateForm 实例作为动态数据传递给 Form 字段。
	// 请注意，在发送响应时我们使用 HTTP 状态码 422 Unprocessable Entity 来表明发生了验证错误。
	if len(form.FieldErrors) > 0 {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

	// 我们还需要更新这一行代码，以便将数据从 snippetCreateForm 实例传递给我们的 Insert() 方法。
	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)

	// 初始化一个新的createSnippetForm实例并将其传递给模板。请注意，
	// 这也是为表单设置任何默认值或“初始值”值的好机会——这里我们将代码段过期的初始值设置为365天。
	data.Form = snippetCreateForm{
		Expires: 365,
	}

	app.render(w, http.StatusOK, "create.tmpl", data)
}
