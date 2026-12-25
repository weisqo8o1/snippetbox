package main

import (
	"fmt"
	"net/http"

	"context" // 新增导入

	"github.com/justinas/nosurf" // 新增导入
)

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 注意：此处为便于阅读而分成了多行。您在自己的代码中无需这样做。
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")

		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "0")

		next.ServeHTTP(w, r)
	})
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.infoLog.Printf("%s - %s %s %s", r.RemoteAddr, r.Proto, r.Method, r.URL.RequestURI())

		next.ServeHTTP(w, r)
	})
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 创建一个延迟函数（该函数总会在 Go 展开栈时的 panic 事件中执行）。
		defer func() {
			// 使用内置的 recover 函数来检查是否发生了panic。如果发生了……
			if err := recover(); err != nil {
				// 在响应中设置“Connection: close”标头
				w.Header().Set("Connection", "close")
				// 调用 app.serverError 辅助方法以返回 500 内部服务器错误 响应。
				app.serverError(w, fmt.Errorf("%s", err))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 如果用户未通过身份验证，将他们重定向到登录页面并
		// 从中间件链返回，以便链中后续的处理函数
		// 不会被执行。
		if !app.isAuthenticated(r) {
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
			return
		}

		// 否则设置 "Cache-Control: no-store" 标头，以便需要身份验证的
		// 页面不会存储在用户的浏览器缓存中（或
		// 其他中介缓存中）。
		w.Header().Add("Cache-Control", "no-store")

		// 并调用链中的下一个处理函数。
		next.ServeHTTP(w, r)
	})
}

// 创建一个 NoSurf 中间件函数，它使用设置了 Secure、Path 和 HttpOnly 属性的
// 自定义 CSRF cookie。
func noSurf(next http.Handler) http.Handler {
	csrfHandler := nosurf.New(next)
	csrfHandler.SetBaseCookie(http.Cookie{
		HttpOnly: true,
		Path:     "/",
		Secure:   true,
	})

	return csrfHandler
}

func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 使用 GetInt() 方法从会话中检索 authenticatedUserID 值。
		// 如果会话中没有 "authenticatedUserID" 值，这将返回
		// int 的零值 (0)——在这种情况下，我们像往常一样
		// 调用链中的下一个处理函数并返回。
		id := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
		if id == 0 {
			next.ServeHTTP(w, r)
			return
		}

		// 否则，我们检查具有该 ID 的用户是否存在于我们的
		// 数据库中。
		exists, err := app.users.Exists(id)
		if err != nil {
			app.serverError(w, err)
			return
		}

		// 如果找到了匹配的用户，我们知道该请求来自
		// 数据库中存在的已认证用户。我们创建一个请求的新副本
		// （在请求上下文中包含值为 true 的 isAuthenticatedContextKey）
		// 并将其赋值给 r。
		if exists {
			ctx := context.WithValue(r.Context(), isAuthenticatedContextKey, true)
			r = r.WithContext(ctx)
		}

		// 调用链中的下一个处理函数。
		next.ServeHTTP(w, r)
	})
}
