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

// Page [Public]: content of an error page.
type Page = ui.Page

// UI [Public]: renders an error page.
type UI = ui.UI

// UIFunc [Public]: function used as a UI.
type UIFunc = ui.Func

// Renderer [Public]: function that renders an error page.
type Renderer = engine.Renderer

// Config [Public]: settings and dependencies.
type Config = engine.Config

// Handler [Public]: error page handler.
type Handler = engine.Handler

// New [Public]: creates the handler.
func New(config Config) *Handler {
	return engine.New(config)
}

// DefaultAppName [Public]: reads APP_NAME from the environment.
func DefaultAppName(envFile ...string) string {
	return engine.DefaultAppName(envFile...)
}

// RegisterStyle [Public]: adds a named UI for Config.Style.
func RegisterStyle(name string, layout UI) {
	ui.Register(name, layout)
}

// Styles [Public]: returns the names of all styles.
func Styles() []string {
	return ui.Styles()
}
