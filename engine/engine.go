// Package engine provides HTTP error page resolution and Gin routing without coupling to a UI template.
package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/SORNISITH/error-ui/ui"
	"github.com/gin-gonic/gin"
)

// Renderer can replace the configured UI layout with a direct Gin handler callback.
type Renderer func(*gin.Context, ui.Page)

type Config struct {
	Router      *gin.Engine
	AppName     string
	Brand       string
	EnvFile     string
	HomeURL     string
	HomeLabel   string
	RetryURL    string
	RetryLabel  string
	RoutePrefix string
	Style       string
	UI          ui.UI
	Pages       map[int]ui.Page
	Renderer    Renderer
}

type Handler struct {
	config Config
	ui     ui.UI
}

var defaultPages = map[int]ui.Page{
	http.StatusNotFound:            {Status: http.StatusNotFound, Title: "Page not found", Heading: "Page not found", Description: "The page you are looking for does not exist or has been moved."},
	http.StatusUnauthorized:        {Status: http.StatusUnauthorized, Title: "Authentication required", Heading: "Authentication required", Description: "You need to sign in before accessing this resource."},
	http.StatusForbidden:           {Status: http.StatusForbidden, Title: "Access denied", Heading: "Access denied", Description: "You do not have permission to access this resource."},
	http.StatusInternalServerError: {Status: http.StatusInternalServerError, Title: "Something went wrong", Heading: "Something went wrong", Description: "The server encountered an unexpected error."},
	http.StatusTooManyRequests:     {Status: http.StatusTooManyRequests, Title: "Too many requests", Heading: "Too many requests", Description: "Please wait a moment and try again."},
	http.StatusMethodNotAllowed:    {Status: http.StatusMethodNotAllowed, Title: "Method not allowed", Heading: "Method not allowed", Description: "The requested action is not supported."},
}

func New(config Config) *Handler {
	appName := strings.TrimSpace(config.AppName)
	if appName == "" {
		appName = strings.TrimSpace(config.Brand)
	}
	if appName == "" {
		appName = DefaultAppName(config.EnvFile)
	}
	config.AppName = appName
	if strings.TrimSpace(config.Brand) == "" {
		config.Brand = appName
	}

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
		config.Pages = make(map[int]ui.Page)
	}

	selectedUI := resolveUI(config)
	return &Handler{config: config, ui: selectedUI}
}

func resolveUI(config Config) ui.UI {
	if config.UI != nil {
		return config.UI
	}
	if selected, ok := ui.Get(config.Style); ok {
		return selected
	}
	if fallback, ok := ui.Get(ui.DefaultStyle); ok {
		return fallback
	}
	return nil
}

// Page returns the resolved Page data for an HTTP status code.
func (h *Handler) Page(status int) ui.Page {
	page, ok := h.config.Pages[status]
	if !ok {
		page, ok = defaultPages[status]
	}
	if !ok {
		page = ui.Page{
			Status:      status,
			Title:       http.StatusText(status),
			Heading:     http.StatusText(status),
			Description: "The request could not be completed.",
		}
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
	if page.AppName == "" {
		page.AppName = page.Brand
	}
	if page.AppName == "" {
		page.AppName = h.config.AppName
	}
	if page.Brand == "" {
		page.Brand = page.AppName
	}
	if page.Brand == "" {
		page.Brand = h.config.Brand
	}
	return page
}

// Render writes the configured HTML response with the supplied HTTP status.
func (h *Handler) Render(c *gin.Context, status int) {
	page := h.Page(status)
	if h.config.Renderer != nil {
		h.config.Renderer(c, page)
		return
	}
	if h.ui == nil {
		c.String(status, fmt.Sprintf("%d %s", page.Status, page.Heading))
		return
	}

	ctx := context.Background()
	if c.Request != nil {
		ctx = c.Request.Context()
	}
	var buf bytes.Buffer
	if err := h.ui.Render(ctx, &buf, page); err != nil {
		c.String(status, fmt.Sprintf("%d %s", page.Status, page.Heading))
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func (h *Handler) NotFound(c *gin.Context)            { h.Render(c, http.StatusNotFound) }
func (h *Handler) Unauthorized(c *gin.Context)        { h.Render(c, http.StatusUnauthorized) }
func (h *Handler) Forbidden(c *gin.Context)           { h.Render(c, http.StatusForbidden) }
func (h *Handler) MethodNotAllowed(c *gin.Context)    { h.Render(c, http.StatusMethodNotAllowed) }
func (h *Handler) InternalServerError(c *gin.Context) { h.Render(c, http.StatusInternalServerError) }
func (h *Handler) TooManyRequests(c *gin.Context)     { h.Render(c, http.StatusTooManyRequests) }

// Init:
//
//	err := errorui.New(errorui.Config{Router: r, Style: "default"}).Init()
func (h *Handler) Init() error {
	if h.config.Router == nil {
		return errors.New("error-ui: Router is required")
	}
	h.Register(h.config.Router)
	return nil
}

// Register: errorPages.Register(r) // same as Init with Config.Router
func (h *Handler) Register(router *gin.Engine) {
	if router == nil {
		return
	}
	router.NoRoute(h.NotFound)
	router.NoMethod(h.MethodNotAllowed)
	h.RegisterPreviewRoutes(router)
}

// RegisterPreviewRoutes mounts preview endpoints under RoutePrefix without altering NoRoute/NoMethod.
func (h *Handler) RegisterPreviewRoutes(router gin.IRouter) {
	if router == nil {
		return
	}
	group := router.Group(h.config.RoutePrefix)
	group.GET("/404", h.NotFound)
	group.GET("/401", h.Unauthorized)
	group.GET("/403", h.Forbidden)
	group.GET("/405", h.MethodNotAllowed)
	group.GET("/500", h.InternalServerError)
	group.GET("/429", h.TooManyRequests)
}
