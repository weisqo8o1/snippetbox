package main

import (
	"github.com/julienschmidt/httprouter"
	"github.com/justinas/alice"

	"net/http"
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

	// 保持静态文件路由不变。
	fileServer := http.FileServer(http.Dir("./ui/static/"))
	router.Handler(http.MethodGet, "/static/*filepath", http.StripPrefix("/static", fileServer))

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
