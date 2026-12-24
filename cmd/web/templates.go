package main

import (
	"html/template"
	"path/filepath"

	"time" // 新引入

	"snippetbox.alexedwards.net/internal/models"
)

// Add a Form field with the type "any".
type templateData struct {
	CurrentYear int
	Snippet     *models.Snippet

	Snippets []*models.Snippet
	Form     any

	Flash           string // 向 templateData 结构体添加一个 Flash 字段。
	IsAuthenticated bool   // 向 templateData 结构体添加一个 IsAuthenticated 字段。
	CSRFToken       string // 添加一个 CSRFToken 字段。
}

// 编写一个名为 humanDate 的函数，该函数返回一个格式良好的字符串，表示 time.Time 对象。
func humanDate(t time.Time) string {
	return t.Format("02 Jan 2006 at 15:04")
}

// 初始化一个 template.FuncMap 对象，并将其存储在全局变量中。
// 这本质上是一个以字符串为键的映射，用于在自定义模板函数的名称与相应函数之间进行查找。
var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("./ui/html/pages/*.tmpl")

	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		// 必须在调用 ParseFiles() 方法之前，将 template.FuncMap 注册到模板集。
		// 这意味着我们必须使用 template.New() 创建一个空的模板集，
		// 使用 Funcs() 方法注册 template.FuncMap，然后像往常一样解析文件。
		ts, err := template.New(name).Funcs(functions).ParseFiles("./ui/html/base.tmpl")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseGlob("./ui/html/partials/*.tmpl")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		cache[name] = ts
	}

	return cache, nil
}
