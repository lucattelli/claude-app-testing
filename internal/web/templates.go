package web

import (
	"embed"
	"html/template"
	"io"
)

//go:embed all:templates
var templatesFS embed.FS

//go:embed all:static
var StaticFS embed.FS

var funcMap = template.FuncMap{
	"today":      Today,
	"formatDate": FormatDate,
}

type Templates struct {
	pages map[string]*template.Template
}

var pageNames = []string{
	"register.html",
	"login.html",
	"dashboard.html",
	"item_new.html",
	"item_detail.html",
	"archive.html",
}

func LoadTemplates() (*Templates, error) {
	t := &Templates{pages: make(map[string]*template.Template)}
	for _, name := range pageNames {
		tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFS(templatesFS,
			"templates/layout.html", "templates/"+name)
		if err != nil {
			return nil, err
		}
		t.pages[name] = tmpl
	}
	return t, nil
}

func (t *Templates) Render(w io.Writer, page string, data any) error {
	return t.pages[page].ExecuteTemplate(w, "layout.html", data)
}
