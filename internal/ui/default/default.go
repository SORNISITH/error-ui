// Package defaultui: style "default" (auto-registered).
package defaultui

import (
	"context"
	"embed"
	"html/template"
	"io"

	"github.com/SORNISITH/error-ui/internal/ui"
)

//go:embed page.html style.css
var assets embed.FS

var (
	pageTemplate = template.Must(template.ParseFS(assets, "page.html"))
	styleCSS     = mustReadCSS("style.css")
)

// mustReadCSS [Private]: reads an embedded CSS file.
func mustReadCSS(name string) template.CSS {
	raw, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return template.CSS(raw)
}

// viewData [Private]: data for the page template.
type viewData struct {
	ui.Page
	CSS     template.CSS
	Percent float64
}

// Layout [Public]: default error page.
type Layout struct{}

// New [Public]: creates the default layout.
func New() *Layout {
	return &Layout{}
}

// Render [Public]: writes the page as HTML.
func (Layout) Render(_ context.Context, w io.Writer, page ui.Page) error {
	return pageTemplate.Execute(w, viewData{
		Page:    page,
		CSS:     styleCSS,
		Percent: page.Scale * 100,
	})
}

// init [Private]: registers the "default" style.
func init() {
	ui.Register(ui.DefaultStyle, New())
}
