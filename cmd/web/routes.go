package main

import (
	"github.com/julienschmidt/httprouter"
	"github.com/justinas/alice"

	"net/http"

	"snippetbox.alexedwards.net/ui" // 新增导入
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	// 创建一个处理函数，它包装我们的 notFound() 辅助函数，
	// 然后将其指定为 404 未找到响应的自定义处理程序。
	// 您还可以通过以相同的方式设置 router.MethodNotAllowed，
	// 为 405 方法不允许响应设置自定义处理程序。
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notFound(w)
	})

	// 获取 ui.Files 嵌入式文件系统并将其转换为 http.FS 类型，
	// 以便它满足 http.FileSystem 接口。然后我们将其传递给
	// http.FileServer() 函数以创建文件服务器处理函数。
	fileServer := http.FileServer(http.FS(ui.Files))

	// 我们的静态文件包含在 ui.Files 嵌入式文件系统的 "static"
	// 文件夹中。因此，举个例子，我们的 CSS 样式表位于
	// "static/css/main.css"。这意味着我们现在不再需要从
	// 请求 URL 中剥离 / 前缀——任何以 /static/ 开头的
	// 请求都可以直接传递给文件服务器，并且只要文件存在，
	// 相应的静态文件就会被提供。
	router.Handler(http.MethodGet, "/static/*filepath", fileServer)

	// 将 authenticate() 中间件添加到链中。
	dynamic := alice.New(app.sessionManager.LoadAndSave, noSurf, app.authenticate)

	router.Handler(http.MethodGet, "/", dynamic.ThenFunc(app.home))
	router.Handler(http.MethodGet, "/snippet/view/:id", dynamic.ThenFunc(app.snippetView))
	router.Handler(http.MethodGet, "/user/signup", dynamic.ThenFunc(app.userSignup))
	router.Handler(http.MethodPost, "/user/signup", dynamic.ThenFunc(app.userSignupPost))
	router.Handler(http.MethodGet, "/user/login", dynamic.ThenFunc(app.userLogin))
	router.Handler(http.MethodPost, "/user/login", dynamic.ThenFunc(app.userLoginPost))

	// 因为 'protected' 中间件链附加到了 'dynamic' 链上，
	// 所以下面的三个路由也会使用 nosurf 中间件。
	protected := dynamic.Append(app.requireAuthentication)

	router.Handler(http.MethodGet, "/snippet/create", protected.ThenFunc(app.snippetCreate))
	router.Handler(http.MethodPost, "/snippet/create", protected.ThenFunc(app.snippetCreatePost))
	router.Handler(http.MethodPost, "/user/logout", protected.ThenFunc(app.userLogoutPost))

	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)
	return standard.Then(router)
}
