// Package defaultui: style "default" (auto-registered).
package defaultui

import (
	"context"
	"embed"
	"html/template"
	"io"

	"github.com/SORNISITH/error-ui/ui"
)

//go:embed page.html style.css
var assets embed.FS

var (
	pageTemplate = template.Must(template.ParseFS(assets, "page.html"))
	styleCSS     = mustReadCSS("style.css")
)

func mustReadCSS(name string) template.CSS {
	raw, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return template.CSS(raw)
}

type viewData struct {
	ui.Page
	CSS template.CSS
}

// Layout renders the default error page layout.
type Layout struct{}

// New returns the default error page UI layout.
func New() *Layout {
	return &Layout{}
}

// Render writes the default HTML error page to w.
func (Layout) Render(_ context.Context, w io.Writer, page ui.Page) error {
	return pageTemplate.Execute(w, viewData{
		Page: page,
		CSS:  styleCSS,
	})
}

func init() {
	ui.Register(ui.DefaultStyle, New())
}
