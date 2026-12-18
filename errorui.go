// Package errorui:
//
//	err := errorui.New(errorui.Config{Router: r}).Init()
//
// Routes: NoRoute -> 404, NoMethod -> 405, GET /errors/{401,403,404,405,429,500}
// Custom: Config{Style: "mine", UI: myUI, Pages: map[int]errorui.Page{404: {Heading: "Gone"}}, Renderer: fn}
//
//	errorui.RegisterStyle("mine", errorui.UIFunc(func(ctx context.Context, w io.Writer, p errorui.Page) error { ... }))
package errorui

import (
	"github.com/SORNISITH/error-ui/engine"
	"github.com/SORNISITH/error-ui/ui"
	_ "github.com/SORNISITH/error-ui/ui/default"
)

// Page describes the content rendered for an HTTP error.
type Page = ui.Page

// UI renders a Page into an output writer.
type UI = ui.UI

// UIFunc adapts a render function to the UI interface.
type UIFunc = ui.Func

// Renderer can replace the package's configured UI layout.
type Renderer = engine.Renderer

// Config: Router Style UI Pages Renderer HomeURL RoutePrefix AppName
type Config = engine.Config

type Handler = engine.Handler

func New(config Config) *Handler {
	return engine.New(config)
}

// DefaultAppName reads APP_NAME from the environment or .env file.
func DefaultAppName(envFile ...string) string {
	return engine.DefaultAppName(envFile...)
}

// RegisterStyle registers a named UI layout for selection via Config.Style.
func RegisterStyle(name string, layout UI) {
	ui.Register(name, layout)
}

// Styles returns the sorted names of all registered UI layouts.
func Styles() []string {
	return ui.Styles()
}
