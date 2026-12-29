package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"snippetbox.alexedwards.net/internal/assert"
)

func TestPing(t *testing.T) {
	// 初始化一个新的 httptest.ResponseRecorder。
	rr := httptest.NewRecorder()

	// 初始化一个新的虚拟 http.Request。
	r, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	// 调用 ping 处理函数，传入
	// httptest.ResponseRecorder 和 http.Request。
	ping(rr, r)

	// 在 http.ResponseRecorder 上调用 Result() 方法，以获取
	// 由 ping 处理函数生成的 http.Response。
	rs := rr.Result()

	// 检查 ping 处理函数写入的状态码是否为 200。
	assert.Equal(t, rs.StatusCode, http.StatusOK)

	// 我们还可以检查 ping 处理函数写入的响应体
	// 是否等于 "OK"。
	defer rs.Body.Close()
	body, err := io.ReadAll(rs.Body)
	if err != nil {
		t.Fatal(err)
	}
	bytes.TrimSpace(body)

	assert.Equal(t, string(body), "OK")
}
