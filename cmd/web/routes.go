package main

import (
	"github.com/julienschmidt/httprouter" // New import

	"net/http"

	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	// 初始化路由器。
	router := httprouter.New()

	// 更新静态文件路由的模式。
	fileServer := http.FileServer(http.Dir("./ui/static/"))
	router.Handler(http.MethodGet, "/static/*filepath", http.StripPrefix("/static", fileServer))

	// 然后使用适当的方法、模式和处理程序来创建路由。
	router.HandlerFunc(http.MethodGet, "/", app.home)
	router.HandlerFunc(http.MethodGet, "/snippet/view/:id", app.snippetView)
	router.HandlerFunc(http.MethodGet, "/snippet/create", app.snippetCreate)
	router.HandlerFunc(http.MethodPost, "/snippet/create", app.snippetCreatePost)

	// 像往常一样创建中间件链。
	standard := alice.New(app.recoverPanic, app.logRequest, secureHeaders)

	//用中间件包装路由器，并像往常一样返回它。
	return standard.Then(router)
}
