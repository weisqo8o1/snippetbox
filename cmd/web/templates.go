package main

import (
	"html/template"

	"io/fs" // 新增导入
	"path/filepath"

	"time" // 新引入

	"snippetbox.alexedwards.net/internal/models"
	"snippetbox.alexedwards.net/ui" // 新增导入
)

type templateData struct {
	CurrentYear int
	Snippet     *models.Snippet

	Snippets []*models.Snippet
	Form     any

	Flash           string // 向 templateData 结构体添加一个 Flash 字段。
	IsAuthenticated bool   // 向 templateData 结构体添加一个 IsAuthenticated 字段。
	CSRFToken       string // 添加一个 CSRFToken 字段。
}

func humanDate(t time.Time) string {
	// 如果时间是零值，则返回空字符串。
	if t.IsZero() {
		return ""
	}

	// 在格式化之前将时间转换为 UTC。
	return t.UTC().Format("02 Jan 2006 at 15:04")
}

// 初始化一个 template.FuncMap 对象，并将其存储在全局变量中。
// 这本质上是一个以字符串为键的映射，用于在自定义模板函数的名称与相应函数之间进行查找。
var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	// 使用 fs.Glob() 获取 ui.Files 嵌入式文件系统中所有匹配
	// 'html/pages/*.tmpl' 模式的文件路径切片。这本质上
	// 就像以前一样，为我们提供了应用程序所有 'page' 模板的切片。
	pages, err := fs.Glob(ui.Files, "html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		// 创建一个包含我们想要解析的模板的文件路径
		// 模式的切片。
		patterns := []string{
			"html/base.tmpl",
			"html/partials/*.tmpl",
			page,
		}

		// 使用 ParseFS() 而不是 ParseFiles() 从
		// ui.Files 嵌入式文件系统解析模板文件。
		ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files, patterns...)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}
