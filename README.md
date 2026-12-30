# error-ui: Error pages for Go

**[Example](https://sornisith.github.io/example/error-ui)**

Shows clean pages for errors such as 401, 403, 404, 405, 429 and 500 in a Gin app. Change the text, the buttons and the style, or use your own design.

![error-ui](screenshot.png)

## Configuration

```go
err := errorui.New(errorui.Config{
	Router:      router,
	HomeURL:     "/",
	HomeLabel:   "Back to home",
	RoutePrefix: "/errors",
	Style:       "default",
}).Init()
```

### `errorui.Config`

| Field | Type | Default / Notes |
| --- | --- | --- |
| `Router` | `*gin.Engine` | set -> `Init` mounts routes |
| `AppName` | `string` | env `APP_NAME` |
| `Brand` | `string` | alias of `AppName` |
| `HomeURL` | `string` | `"/"` |
| `HomeLabel` | `string` | `"Go to homepage"` |
| `RetryURL` | `string` | `HomeURL` |
| `RetryLabel` | `string` | `"Try again"` |
| `RoutePrefix` | `string` | `"/errors"` |
| `Style` | `string` | `"default"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; phones always `1` |
| `UI` | `errorui.UI` | overrides `Style` |
| `Pages` | `map[int]errorui.Page` | per-status text |
| `Renderer` | `errorui.Renderer` | overrides `UI` |

## Custom

```go
errorui.Config{Pages: map[int]errorui.Page{404: {Heading: "Gone", Description: "Moved."}}}
errorui.Config{Renderer: func(c *gin.Context, p errorui.Page) { c.JSON(p.Status, p) }}
```

New style in your app, folder `minimal/`:

```go
package minimal

import (
	"context"
	"embed"
	"html/template"
	"io"

	errorui "github.com/SORNISITH/error-ui"
)

//go:embed page.html
var assets embed.FS

var tmpl = template.Must(template.ParseFS(assets, "page.html"))

type Layout struct{}

func New() *Layout { return &Layout{} }

func (Layout) Render(_ context.Context, w io.Writer, page errorui.Page) error {
	return tmpl.Execute(w, page)
}

func init() {
	errorui.RegisterStyle("minimal", New())
}
```

```go
import (
	errorui "github.com/SORNISITH/error-ui"
	_ "my-app/minimal"
)

errorui.New(errorui.Config{Router: router, Style: "minimal"}).Init()
```

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
```

## API

- `errorui.New(config Config) *Handler`
- `(h *Handler) Init() error`
- `errorui.RegisterStyle(name string, layout UI)`
- `errorui.Styles() []string`
- `(h *Handler) Register(router *gin.Engine)`
- `(h *Handler) RegisterPreviewRoutes(router gin.IRouter)`
- `(h *Handler) Render(c *gin.Context, status int)`
- `(h *Handler) Page(status int) Page`
- `(h *Handler) NotFound(c *gin.Context)`
- `(h *Handler) Unauthorized(c *gin.Context)`
- `(h *Handler) Forbidden(c *gin.Context)`
- `(h *Handler) MethodNotAllowed(c *gin.Context)`
- `(h *Handler) InternalServerError(c *gin.Context)`
- `(h *Handler) TooManyRequests(c *gin.Context)`

## Endpoints

Under `RoutePrefix` (default `/errors`), plus `NoRoute` -> 404, `NoMethod` -> 405:

| Method | Path | Status |
| --- | --- | ---: |
| `GET` | `/errors/:code` | the same: `401` `403` `404` `405` `429` `500` |
