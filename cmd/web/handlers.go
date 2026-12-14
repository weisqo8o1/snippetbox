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

	title := r.PostForm.Get("title")
	content := r.PostForm.Get("content")
	expires, err := strconv.Atoi(r.PostForm.Get("expires"))

	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 初始化一个映射，用于存放表单字段的验证错误。
	fieldErrors := make(map[string]string)

	// 检查标题值是否非空且长度不超过 100 个字符。
	// 如果任一检查未通过，则使用字段名作为键，将消息添加到 errors 映射中。
	if strings.TrimSpace(title) == "" {
		fieldErrors["title"] = "This field cannot be blank"
	} else if utf8.RuneCountInString(title) > 100 {
		fieldErrors["title"] = "This field cannot be more than 100 characters long"
	}

	// 检查 Content 值是否非空。
	if strings.TrimSpace(content) == "" {
		fieldErrors["content"] = "This field cannot be blank"
	}

	// 检查 expires 值是否与允许的值之一（1、7 或 365）匹配
	if expires != 1 && expires != 7 && expires != 365 {
		fieldErrors["expires"] = "This field must equal 1, 7 or 365"
	}

	// 如果存在任何错误，将其以纯文本 HTTP 响应的形式输出，并从处理程序中返回。
	if len(fieldErrors) > 0 {
		fmt.Fprint(w, fieldErrors)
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
