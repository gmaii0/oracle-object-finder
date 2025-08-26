package web

import (
	"embed"
	"html/template"
)

//go:embed page.html diag.html
var tplFS embed.FS

var tpl = template.Must(template.ParseFS(tplFS, "page.html", "diag.html"))
