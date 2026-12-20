package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"snippetbox.alexedwards.net/internal/validator" // 新增导入

	"snippetbox.alexedwards.net/internal/models"
)

// 移除显式的 FieldErrors 结构体字段，改为嵌入 Validator
// 类型。嵌入意味着我们的 snippetCreateForm “继承”了
// Validator 类型的所有字段和方法（包括 FieldErrors 字段）。
type snippetCreateForm struct {
	Title   string
	Content string
	Expires int
	validator.Validator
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

	expires, err := strconv.Atoi(r.PostForm.Get("expires"))
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form := snippetCreateForm{
		Title:   r.PostForm.Get("title"),
		Content: r.PostForm.Get("content"),
		Expires: expires,
		// 从这里移除 FieldErrors 的赋值。
	}

	// 因为 Validator 类型被嵌入到了 snippetCreateForm 结构体中，
	// 我们可以直接在其上调用 CheckField() 来执行验证检查。
	// 如果检查结果不为 true，CheckField() 会将提供的键和错误消息添加到
	// FieldErrors 映射中。例如，在
	// 这里的第一行，我们“检查 form.Title 字段不为空”。在
	// 第二行，我们“检查 form.Title 字段的最大字符
	// 长度为 100”，以此类推。
	form.CheckField(validator.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters long")
	form.CheckField(validator.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validator.PermittedInt(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")

	// 使用 Valid() 方法查看是否有任何检查失败。如果有，
	// 则像以前一样传入表单重新渲染模板。
	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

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
