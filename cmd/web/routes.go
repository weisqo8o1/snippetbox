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

	// 创建一个新的中间件链，包含特定于我们动态应用路由的中间件。
	// 目前，这个链只包含 LoadAndSave 会话中间件，但稍后我们会向其中添加更多内容。
	dynamic := alice.New(app.sessionManager.LoadAndSave)

	// 更新这些路由，以使用新的 dynamic 中间件链，后跟适当的处理函数。
	// 注意，因为 alice 的 ThenFunc() 方法返回的是 http.Handler（而不是 http.HandlerFunc），
	// 我们还需要改用 router.Handler() 方法来注册路由。
	router.Handler(http.MethodGet, "/", dynamic.ThenFunc(app.home))
	router.Handler(http.MethodGet, "/snippet/view/:id", dynamic.ThenFunc(app.snippetView))
	router.Handler(http.MethodGet, "/snippet/create", dynamic.ThenFunc(app.snippetCreate))
	router.Handler(http.MethodPost, "/snippet/create", dynamic.ThenFunc(app.snippetCreatePost))

	// 添加五个新路由，它们都使用我们的 'dynamic' 中间件链。
	router.Handler(http.MethodGet, "/user/signup", dynamic.ThenFunc(app.userSignup))
	router.Handler(http.MethodPost, "/user/signup", dynamic.ThenFunc(app.userSignupPost))
	router.Handler(http.MethodGet, "/user/login", dynamic.ThenFunc(app.userLogin))
	router.Handler(http.MethodPost, "/user/login", dynamic.ThenFunc(app.userLoginPost))
	router.Handler(http.MethodPost, "/user/logout", dynamic.ThenFunc(app.userLogoutPost))

	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)
	return standard.Then(router)
}
