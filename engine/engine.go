// Package engine: errors := engine.New(engine.Config{Router: r}); err := errors.Init()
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

// Renderer [Public]: function that renders an error page.
type Renderer func(*gin.Context, ui.Page)

// Config [Public]: settings and dependencies.
type Config struct {
	Router  *gin.Engine
	AppName string
	Brand   string
	// Deprecated: set APP_NAME in the environment.
	EnvFile     string
	HomeURL     string
	HomeLabel   string
	RetryURL    string
	RetryLabel  string
	RoutePrefix string
	Style       string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; phones keep 1
	Scale    float64
	UI       ui.UI
	Pages    map[int]ui.Page
	Renderer Renderer
}

// Handler [Public]: error page handler.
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

// New [Public]: creates the handler.
func New(config Config) *Handler {
	appName := strings.TrimSpace(config.AppName)
	if appName == "" {
		appName = strings.TrimSpace(config.Brand)
	}
	if appName == "" {
		appName = DefaultAppName()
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
	if config.Scale == 0 {
		config.Scale = 1.5
	}
	if config.Pages == nil {
		config.Pages = make(map[int]ui.Page)
	}

	selectedUI := resolveUI(config)
	return &Handler{config: config, ui: selectedUI}
}

// resolveUI [Private]: picks the UI from the config.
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

// Page [Public]: returns the page data for a status.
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
	if page.Scale == 0 {
		page.Scale = h.config.Scale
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

// Render [Public]: writes the error page for a status.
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

// NotFound [Public]: writes the 404 page.
func (h *Handler) NotFound(c *gin.Context) { h.Render(c, http.StatusNotFound) }

// Unauthorized [Public]: writes the 401 page.
func (h *Handler) Unauthorized(c *gin.Context) { h.Render(c, http.StatusUnauthorized) }

// Forbidden [Public]: writes the 403 page.
func (h *Handler) Forbidden(c *gin.Context) { h.Render(c, http.StatusForbidden) }

// MethodNotAllowed [Public]: writes the 405 page.
func (h *Handler) MethodNotAllowed(c *gin.Context) { h.Render(c, http.StatusMethodNotAllowed) }

// InternalServerError [Public]: writes the 500 page.
func (h *Handler) InternalServerError(c *gin.Context) { h.Render(c, http.StatusInternalServerError) }

// TooManyRequests [Public]: writes the 429 page.
func (h *Handler) TooManyRequests(c *gin.Context) { h.Render(c, http.StatusTooManyRequests) }

// Init [Public]: mounts the error pages on Config.Router.
func (h *Handler) Init() error {
	if h.config.Router == nil {
		return errors.New("error-ui: Router is required")
	}
	if !(h.config.Scale >= 0.5 && h.config.Scale <= 3) {
		return errors.New("error-ui: Scale must be 0.5 to 3")
	}
	h.Register(h.config.Router)
	return nil
}

// Register [Public]: mounts the error pages on a router.
func (h *Handler) Register(router *gin.Engine) {
	if router == nil {
		return
	}
	router.HandleMethodNotAllowed = true
	router.NoRoute(h.NotFound)
	router.NoMethod(h.MethodNotAllowed)
	h.RegisterPreviewRoutes(router)
}

// RegisterPreviewRoutes [Public]: mounts the preview pages under RoutePrefix.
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
