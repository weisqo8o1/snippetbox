package main

import (
	"html/template" // 新引入
	"path/filepath" // 新引入

	"snippetbox.alexedwards.net/internal/models"
)

// 在 templateData 结构体中包含一个 Snippets 字段
type templateData struct {
	Snippet  *models.Snippet
	Snippets []*models.Snippet
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	pages, err := filepath.Glob("./ui/html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		// 将基础模板文件解析为模板集。
		ts, err := template.ParseFiles("./ui/html/base.tmpl")
		if err != nil {
			return nil, err
		}

		// 调用 ParseGlob() *在此模板集上* 以添加所有局部视图
		ts, err = ts.ParseGlob("./ui/html/partials/*.tmpl")
		if err != nil {
			return nil, err
		}
		// 请在此模板集中调用 ParseFiles()，以添加页面模板。
		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		// 像往常一样，将模板集添加到地图中……
		cache[name] = ts
	}

	return cache, nil
}
