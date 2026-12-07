package main

import "snippetbox.alexedwards.net/internal/models"

// 在 templateData 结构体中包含一个 Snippets 字段
type templateData struct {
	Snippet  *models.Snippet
	Snippets []*models.Snippet
}
