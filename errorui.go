// Package errorui provides reusable HTML error pages and Gin handlers.
package errorui

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Page describes the content rendered for an HTTP error.
type Page struct {
	Status      int
	Title       string
	Heading     string
	Description string
	HomeURL     string
	HomeLabel   string
	RetryURL    string
	RetryLabel  string
	RequestID   string
	Brand       string
}

// Renderer can replace the package's built-in HTML page renderer.
type Renderer func(*gin.Context, Page)

// Config controls the page appearance and optional direct error routes.
type Config struct {
	Brand       string
	HomeURL     string
	HomeLabel   string
	RetryURL    string
	RetryLabel  string
	RoutePrefix string
	Pages       map[int]Page
	Renderer    Renderer
}

// Handler renders default pages for common HTTP errors.
type Handler struct {
	config Config
	tmpl   *template.Template
}

var defaultPages = map[int]Page{
	http.StatusNotFound:            {Status: http.StatusNotFound, Title: "Page not found", Heading: "Page not found", Description: "The page you are looking for does not exist or has been moved."},
	http.StatusUnauthorized:        {Status: http.StatusUnauthorized, Title: "Authentication required", Heading: "Authentication required", Description: "You need to sign in before accessing this resource."},
	http.StatusForbidden:           {Status: http.StatusForbidden, Title: "Access denied", Heading: "Access denied", Description: "You do not have permission to access this resource."},
	http.StatusInternalServerError: {Status: http.StatusInternalServerError, Title: "Something went wrong", Heading: "Something went wrong", Description: "The server encountered an unexpected error."},
	http.StatusTooManyRequests:     {Status: http.StatusTooManyRequests, Title: "Too many requests", Heading: "Too many requests", Description: "Please wait a moment and try again."},
	http.StatusMethodNotAllowed:    {Status: http.StatusMethodNotAllowed, Title: "Method not allowed", Heading: "Method not allowed", Description: "The requested action is not supported."},
}

const defaultHTML = `<!doctype html>
<html lang="en"><head hx-head="append">
<link rel="preload" href="/static/htmx/htmx.min.js" as="script"/>
<link rel="preload" href="/static/htmx/hx-extension-bundle.min.js" as="script"/><link rel="preload" href="/static/font/inter-v20-latin-regular.woff2" as="font" type="font/woff2" crossorigin/>
<title>{{.Title}}</title><meta charset="UTF-8"/><meta name="viewport" content="width=device-width, initial-scale=1.0"/>
<meta http-equiv="Accept-CH" content="DPR, Viewport-Width, Width"/><meta name="htmx-config" content="{&#34;historyCache&#34;:{&#34;disable&#34;:false,&#34;size&#34;:20,&#34;refreshOnMiss&#34;:true,&#34;swapStyle&#34;:&#34;outerMorph&#34;}}"/>
<script src="/static/htmx/htmx.min.js"></script><script src="/static/htmx/hx-extension-bundle.min.js"></script>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;line-height:1.5;color:#18181b}h1,p{margin:0;font-size:inherit;font-weight:inherit}
.relative{position:relative}.w-screen{width:100vw}.h-screen{height:100vh}.min-h-screen{min-height:100vh}.flex{display:flex}.items-center{align-items:center}.justify-center{justify-content:center}.px-6{padding-left:1.5rem;padding-right:1.5rem}
.bg-zinc-50{background-color:#fafafa}.w-full{width:100%}.max-w-xl{max-width:36rem}.text-center{text-align:center}.mb-8{margin-bottom:2rem}.text-8xl{font-size:6rem;line-height:1}.font-semibold{font-weight:600}.font-mono{font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace}.tracking-tight{letter-spacing:-.025em}.text-primary{color:var(--color-primary,var(--primary,#4f46e5))}
.mx-auto{margin-left:auto;margin-right:auto}.mt-4{margin-top:1rem}.h-px{height:1px}.w-16{width:4rem}.bg-zinc-300{background-color:#d4d4d8}.text-2xl{font-size:1.5rem;line-height:2rem}.text-zinc-900{color:#18181b}.mt-3{margin-top:.75rem}.text-sm{font-size:.875rem;line-height:1.25rem}.leading-6{line-height:1.5rem}.text-zinc-500{color:#71717a}.mt-8{margin-top:2rem}.gap-3{gap:.75rem}.text-xs{font-size:.75rem;line-height:1rem}.text-zinc-400{color:#a1a1aa}
a{color:inherit;text-decoration:none}.h-10{height:2.5rem}.px-4{padding-left:1rem;padding-right:1rem}.inline-flex{display:inline-flex}.border{border-width:1px;border-style:solid}.border-zinc-300{border-color:#d4d4d8}.bg-white{background-color:#fff}.text-zinc-700{color:#3f3f46}.font-medium{font-weight:500}.hover\\:bg-zinc-100:hover{background-color:#f4f4f5}.transition{transition-property:color,background-color,border-color,box-shadow;transition-duration:150ms}.rounded-md{border-radius:.375rem}.shadow-sm{box-shadow:0 1px 2px 0 rgb(0 0 0/.05)}.bg-primary{background-color:var(--color-primary,var(--primary,#4f46e5))}.text-white{color:#fff}.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}
</style>
</head><body hx-boost="true" class="relative w-screen h-screen">
<main class="min-h-screen flex items-center justify-center bg-zinc-50 px-6" id="error-page"><div class="w-full max-w-xl text-center">
<div class="mb-8"><div class="text-8xl font-semibold font-mono tracking-tight text-primary">{{.Status}}</div><div class="mx-auto mt-4 h-px w-16 bg-zinc-300"></div></div>
<h1 class="text-2xl font-semibold text-zinc-900">{{.Heading}}</h1><p class="mt-3 text-sm leading-6 text-zinc-500">{{.Description}}</p>
<div class="mt-8 flex justify-center items-center gap-3"><a href="{{.RetryURL}}" hx-preload="mouseover" preload-images="true" hx-get="{{.RetryURL}}" hx-target="body" hx-push-url="true" class="h-10 px-4 inline-flex items-center justify-center border border-zinc-300 bg-white text-zinc-700 text-sm font-medium hover:bg-zinc-100 transition rounded-md shadow-sm">{{.RetryLabel}}</a>
<a href="{{.HomeURL}}" hx-get="{{.HomeURL}}" hx-reload="mouseover" preload-images="true" hx-target="body" hx-push-url="true" class="h-10 px-4 inline-flex items-center justify-center bg-primary text-white text-sm font-medium transition rounded-md shadow-sm">{{.HomeLabel}}</a></div>
{{if .RequestID}}<p class="mt-8 text-xs text-zinc-400 font-mono">Request ID: {{.RequestID}}</p>{{end}}</div></main>{{if .Brand}}<span class="sr-only">{{.Brand}}</span>{{end}}</body></html>`

// New creates an error handler with default page values.
func New(config Config) *Handler {
	if config.HomeURL == "" {
		config.HomeURL = "/"
	}
	if config.HomeLabel == "" {
		config.HomeLabel = "Go to homepage"
	}
	if config.RetryURL == "" {
		config.RetryURL = config.HomeURL
	}
	if config.RetryLabel == "" {
		config.RetryLabel = "Try again"
	}
	if config.RoutePrefix == "" {
		config.RoutePrefix = "/errors"
	}
	config.RoutePrefix = "/" + strings.Trim(config.RoutePrefix, "/")
	if config.Pages == nil {
		config.Pages = make(map[int]Page)
	}
	parsed := template.Must(template.New("error").Parse(defaultHTML))
	return &Handler{config: config, tmpl: parsed}
}

// Page returns the configured page for a status code.
func (h *Handler) Page(status int) Page {
	page, ok := h.config.Pages[status]
	if !ok {
		page, ok = defaultPages[status]
	}
	if !ok {
		page = Page{Status: status, Title: http.StatusText(status), Heading: http.StatusText(status), Description: "The request could not be completed."}
	}
	if page.Status == 0 {
		page.Status = status
	}
	if page.Title == "" {
		page.Title = http.StatusText(status)
	}
	if page.Heading == "" {
		page.Heading = page.Title
	}
	if page.Description == "" {
		page.Description = "The request could not be completed."
	}
	if page.HomeURL == "" {
		page.HomeURL = h.config.HomeURL
	}
	if page.HomeLabel == "" {
		page.HomeLabel = h.config.HomeLabel
	}
	if page.RetryURL == "" {
		page.RetryURL = h.config.RetryURL
	}
	if page.RetryLabel == "" {
		page.RetryLabel = h.config.RetryLabel
	}
	if page.Brand == "" {
		page.Brand = h.config.Brand
	}
	return page
}

// Render writes the configured HTML response with the supplied status.
func (h *Handler) Render(c *gin.Context, status int) {
	page := h.Page(status)
	if h.config.Renderer != nil {
		h.config.Renderer(c, page)
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(status)
	if err := h.tmpl.Execute(c.Writer, page); err != nil {
		c.Abort()
	}
}

func (h *Handler) NotFound(c *gin.Context)            { h.Render(c, http.StatusNotFound) }
func (h *Handler) Unauthorized(c *gin.Context)        { h.Render(c, http.StatusUnauthorized) }
func (h *Handler) Forbidden(c *gin.Context)           { h.Render(c, http.StatusForbidden) }
func (h *Handler) InternalServerError(c *gin.Context) { h.Render(c, http.StatusInternalServerError) }
func (h *Handler) TooManyRequests(c *gin.Context)     { h.Render(c, http.StatusTooManyRequests) }

// Register installs catch-all error handlers and preview routes.
func (h *Handler) Register(router *gin.Engine) {
	router.NoRoute(h.NotFound)
	router.NoMethod(func(c *gin.Context) { h.Render(c, http.StatusMethodNotAllowed) })
	group := router.Group(h.config.RoutePrefix)
	group.GET("/404", h.NotFound)
	group.GET("/401", h.Unauthorized)
	group.GET("/403", h.Forbidden)
	group.GET("/405", func(c *gin.Context) { h.Render(c, http.StatusMethodNotAllowed) })
	group.GET("/500", h.InternalServerError)
	group.GET("/429", h.TooManyRequests)
}
