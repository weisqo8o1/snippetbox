package main

import "snippetbox.alexedwards.net/internal/models"

// 定义一个 templateData 类型，用作存放任何要传递给 HTML 模板的动态数据的容器结构。
// 目前它只包含一个字段，但随着开发的推进，我们会向其中添加更多字段。
type templateData struct {
	Snippet *models.Snippet
}
