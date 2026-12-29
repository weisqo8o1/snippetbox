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

// 更新我们的 snippetCreateForm 结构体，包含结构体标签（struct tags），告诉
// 解码器如何将 HTML 表单值映射到不同的结构体字段中。因此，举个例子，
// 这里我们告诉解码器将名为 "title" 的 HTML 表单输入的值存储到
// Title 字段中。结构体标签 `form:"-"` 告诉解码器在解码期间完全忽略该字段。
type snippetCreateForm struct {
	Title               string `form:"title"`
	Content             string `form:"content"`
	Expires             int    `form:"expires"`
	validator.Validator `form:"-"`
}

// 创建一个新的 userSignupForm 结构体。
type userSignupForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

// 创建一个新的 userLoginForm 结构体。
type userLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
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

	params := httprouter.ParamsFromContext(r.Context())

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
	var form snippetCreateForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters long")
	form.CheckField(validator.NotBlank(form.Content), "content", "This field cannot be blank")

	// 使用泛型的 PermittedValue() 函数代替特定类型的 PermittedInt() 函数。
	form.CheckField(validator.PermittedValue(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")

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

	// 使用 Put() 方法将一个字符串值（"Snippet successfully created!"）
	// 和对应的键（"flash"）添加到会话数据中。
	app.sessionManager.Put(r.Context(), "flash", "Snippet successfully created!")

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

// 更新处理函数以便显示注册页面。
func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userSignupForm{}
	app.render(w, http.StatusOK, "signup.tmpl", data)
}

func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {
	// 声明一个 userSignupForm 结构体的零值实例。
	var form userSignupForm

	// 将表单数据解析到 userSignupForm 结构体中。
	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 使用我们的辅助函数验证表单内容。
	form.CheckField(validator.NotBlank(form.Name), "name", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")
	form.CheckField(validator.MinChars(form.Password, 8), "password", "This field must be at least 8 characters long")

	// 如果有任何错误，重新显示注册表单以及 422 状态码。
	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, http.StatusUnprocessableEntity, "signup.tmpl", data)
		return
	}

	// 尝试在数据库中创建一条新的用户记录。如果电子邮件
	// 已存在，则向表单添加一条错误消息并重新显示它。
	err = app.users.Insert(form.Name, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", "Email address is already in use")

			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, http.StatusUnprocessableEntity, "signup.tmpl", data)
		} else {
			app.serverError(w, err)
		}

		return
	}

	// 否则向会话添加一条确认闪存消息，确认
	// 他们的注册成功了。
	app.sessionManager.Put(r.Context(), "flash", "Your signup was successful. Please log in.")

	// 并将用户重定向到登录页面。
	http.Redirect(w, r, "/user/login", http.StatusSeeOther)
}

// 更新处理函数以便显示登录页面。
func (app *application) userLogin(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userLoginForm{}
	app.render(w, http.StatusOK, "login.tmpl", data)
}

func (app *application) userLoginPost(w http.ResponseWriter, r *http.Request) {
	// 将表单数据解码到 userLoginForm 结构体中。
	var form userLoginForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// 对表单做一些验证检查。我们检查电子邮件和
	// 密码都已提供，并检查电子邮件地址的格式
	// 作为一项用户体验上的贴心处理（以防用户打错字）。
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, http.StatusUnprocessableEntity, "login.tmpl", data)
		return
	}

	// 检查凭据是否有效。如果无效，添加一条通用的
	// 非字段错误消息并重新显示登录页面。
	id, err := app.users.Authenticate(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect")

			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, http.StatusUnprocessableEntity, "login.tmpl", data)
		} else {
			app.serverError(w, err)
		}
		return
	}

	// 在当前会话上使用 RenewToken() 方法更改会话
	// ID。当用户的认证状态或权限级别发生变化时（例如
	// 登录和登出操作），生成一个新的会话 ID 是一个好习惯。
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, err)
		return
	}

	// 将当前用户的 ID 添加到会话中，以便他们现在处于
	// “已登录”状态。
	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)

	// 将用户重定向到创建代码片段页面。
	http.Redirect(w, r, "/snippet/create", http.StatusSeeOther)
}

func (app *application) userLogoutPost(w http.ResponseWriter, r *http.Request) {
	// 在当前会话上使用 RenewToken() 方法再次更改会话
	// ID。
	err := app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, err)
		return
	}

	// 从会话数据中移除 authenticatedUserID，以便用户处于
	// “已登出”状态。
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")

	// 向会话添加一条闪存消息，向用户确认他们已经
	// 成功登出。
	app.sessionManager.Put(r.Context(), "flash", "You've been logged out successfully!")

	// 将用户重定向到应用程序主页。
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
