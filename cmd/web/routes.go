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

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	router.Handler(http.MethodGet, "/static/*filepath", http.StripPrefix("/static", fileServer))

	router.HandlerFunc(http.MethodGet, "/", app.home)
	router.HandlerFunc(http.MethodGet, "/snippet/view/:id", app.snippetView)
	router.HandlerFunc(http.MethodGet, "/snippet/create", app.snippetCreate)
	router.HandlerFunc(http.MethodPost, "/snippet/create", app.snippetCreatePost)

	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)
	return standard.Then(router)
}
