package main

import (
	"testing"
	"time"
)

func TestHumanDate(t *testing.T) {
	// 初始化一个新的 time.Time 对象并将其传递给 humanDate 函数。
	tm := time.Date(2022, 3, 17, 10, 15, 0, 0, time.UTC)
	hd := humanDate(tm)

	// 检查 humanDate 函数的输出是否是我们期望的格式。
	// 如果不是我们所期望的，使用 t.Errorf() 函数来指示
	// 测试失败，并记录预期值和实际值。
	if hd != "17 Mar 2022 at 10:15" {
		t.Errorf("got %q; want %q", hd, "17 Mar 2022 at 10:15")
	}
}
