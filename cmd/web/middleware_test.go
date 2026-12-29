package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"snippetbox.alexedwards.net/internal/assert"
)

func TestSecureHeaders(t *testing.T) {
	// 初始化一个新的 httptest.ResponseRecorder 和虚拟 http.Request。
	rr := httptest.NewRecorder()

	r, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	// 创建一个模拟的 HTTP 处理函数，我们可以将其传递给 secureHeaders
	// 中间件，它写入 200 状态码和 "OK" 响应体。
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// 将模拟的 HTTP 处理函数传递给我们的 secureHeaders 中间件。因为
	// secureHeaders *返回* 一个 http.Handler，我们可以调用它的 ServeHTTP()
	// 方法，传入 http.ResponseRecorder 和虚拟 http.Request 来
	// 执行它。
	secureHeaders(next).ServeHTTP(rr, r)

	// 在 http.ResponseRecorder 上调用 Result() 方法以获取
	// 测试结果。
	rs := rr.Result()

	// 检查中间件是否在响应上正确设置了 Content-Security-Policy
	// 标头。
	expectedValue := "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com"
	assert.Equal(t, rs.Header.Get("Content-Security-Policy"), expectedValue)

	// 检查中间件是否在响应上正确设置了 Referrer-Policy
	// 标头。
	expectedValue = "origin-when-cross-origin"
	assert.Equal(t, rs.Header.Get("Referrer-Policy"), expectedValue)

	// 检查中间件是否在响应上正确设置了 X-Content-Type-Options
	// 标头。
	expectedValue = "nosniff"
	assert.Equal(t, rs.Header.Get("X-Content-Type-Options"), expectedValue)

	// 检查中间件是否在响应上正确设置了 X-Frame-Options 标头。
	expectedValue = "deny"
	assert.Equal(t, rs.Header.Get("X-Frame-Options"), expectedValue)

	// 检查中间件是否在响应上正确设置了 X-XSS-Protection 标头。
	expectedValue = "0"
	assert.Equal(t, rs.Header.Get("X-XSS-Protection"), expectedValue)

	// 检查中间件是否已正确调用链中的下一个处理函数，
	// 并且响应状态码和响应体符合预期。
	assert.Equal(t, rs.StatusCode, http.StatusOK)

	defer rs.Body.Close()
	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	bytes.TrimSpace(body)

	assert.Equal(t, string(body), "OK")
}
