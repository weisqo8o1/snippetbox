package main

import (
	"testing"
	"time"

	"snippetbox.alexedwards.net/internal/assert" // 新增导入
)

func TestHumanDate(t *testing.T) {
	// 创建一个匿名结构体切片，包含测试用例名称、
	// 传递给 humanDate() 函数的输入（tm 字段）以及预期的输出
	// （want 字段）。
	tests := []struct {
		name string
		tm   time.Time
		want string
	}{
		{
			name: "UTC",
			tm:   time.Date(2022, 3, 17, 10, 15, 0, 0, time.UTC),
			want: "17 Mar 2022 at 10:15",
		},
		{
			name: "Empty",
			tm:   time.Time{},
			want: "",
		},
		{
			name: "CET",
			tm:   time.Date(2022, 3, 17, 10, 15, 0, 0, time.FixedZone("CET", 1*60*60)),
			want: "17 Mar 2022 at 09:15",
		},
	}

	// 遍历测试用例。
	for _, tt := range tests {
		// 使用 t.Run() 函数为每个测试用例运行一个子测试。
		// 此处的第一个参数是测试的名称（用于在日志输出中
		// 标识子测试），第二个参数是一个包含每个测试用例
		// 实际测试逻辑的匿名函数。
		t.Run(tt.name, func(t *testing.T) {
			hd := humanDate(tt.tm)

			// 使用新的 assert.Equal() 辅助函数来比较预期值和实际值。
			assert.Equal(t, hd, tt.want)
		})
	}
}
