package errorui_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	errorui "github.com/SORNISITH/error-ui"
	"github.com/SORNISITH/error-ui/engine"
	"github.com/SORNISITH/error-ui/ui"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestDefaultAppNameFromEnvVar(t *testing.T) {
	t.Setenv("APP_NAME", "Env App")

	h := errorui.New(errorui.Config{})
	page := h.Page(http.StatusNotFound)
	if page.AppName != "Env App" {
		t.Fatalf("AppName = %q, want %q", page.AppName, "Env App")
	}
	if page.Brand != "Env App" {
		t.Fatalf("Brand = %q, want %q", page.Brand, "Env App")
	}
}

func TestDefaultAppNameFromDotEnvFile(t *testing.T) {
	t.Setenv("APP_NAME", "")

	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comment\nexport APP_NAME=\"DotEnv Portal\"\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	t.Chdir(dir)
	h := errorui.New(errorui.Config{})
	page := h.Page(http.StatusInternalServerError)
	if page.AppName != "DotEnv Portal" {
		t.Fatalf("AppName from CWD .env = %q, want %q", page.AppName, "DotEnv Portal")
	}

	// Explicit Config.AppName overrides .env.
	override := errorui.New(errorui.Config{AppName: "Explicit Name"})
	if got := override.Page(http.StatusNotFound).AppName; got != "Explicit Name" {
		t.Fatalf("explicit AppName = %q, want %q", got, "Explicit Name")
	}

	// Legacy Config.Brand also overrides .env.
	legacy := errorui.New(errorui.Config{Brand: "Legacy Brand"})
	if got := legacy.Page(http.StatusNotFound).AppName; got != "Legacy Brand" {
		t.Fatalf("legacy Brand as AppName = %q, want %q", got, "Legacy Brand")
	}
}

func TestDefaultLayoutRenderingAndRoutes(t *testing.T) {
	t.Setenv("APP_NAME", "NZ Share")

	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.GET("/only-get", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	errorui.New(errorui.Config{}).Register(router)

	cases := []struct {
		method string
		path   string
		status int
		want   string
	}{
		{http.MethodGet, "/errors/404", http.StatusNotFound, "Page not found"},
		{http.MethodGet, "/errors/401", http.StatusUnauthorized, "Authentication required"},
		{http.MethodGet, "/errors/403", http.StatusForbidden, "Access denied"},
		{http.MethodGet, "/errors/405", http.StatusMethodNotAllowed, "Method not allowed"},
		{http.MethodGet, "/errors/429", http.StatusTooManyRequests, "Too many requests"},
		{http.MethodGet, "/errors/500", http.StatusInternalServerError, "Something went wrong"},
		{http.MethodGet, "/missing-route", http.StatusNotFound, "Page not found"},
		{http.MethodPost, "/only-get", http.StatusMethodNotAllowed, "Method not allowed"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, rec.Code, tc.status)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("%s %s content-type = %q, want text/html", tc.method, tc.path, ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, tc.want) {
			t.Fatalf("%s %s body missing %q", tc.method, tc.path, tc.want)
		}
		if !strings.Contains(body, "NZ Share") {
			t.Fatalf("%s %s body missing app name from env", tc.method, tc.path)
		}
	}
}

func TestCustomUIAndStyleRegistry(t *testing.T) {
	t.Setenv("APP_NAME", "Custom App")

	// Direct UI injection (completely different layout).
	customLayout := ui.Func(func(_ context.Context, w io.Writer, page ui.Page) error {
		_, err := fmt.Fprintf(w, "<custom-layout data-app=%q>%d:%s</custom-layout>", page.AppName, page.Status, page.Heading)
		return err
	})
	router := gin.New()
	errorui.New(errorui.Config{UI: customLayout}).Register(router)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/errors/404", nil))
	if got := rec.Body.String(); got != `<custom-layout data-app="Custom App">404:Page not found</custom-layout>` {
		t.Fatalf("custom UI output = %q", got)
	}

	// Style registration and selection by name.
	errorui.RegisterStyle("terminal-test", ui.Func(func(_ context.Context, w io.Writer, page ui.Page) error {
		_, err := fmt.Fprintf(w, "<pre>[%s] ERR %d</pre>", page.AppName, page.Status)
		return err
	}))
	styledRouter := gin.New()
	errorui.New(errorui.Config{Style: "terminal-test"}).Register(styledRouter)

	rec2 := httptest.NewRecorder()
	styledRouter.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/errors/500", nil))
	if got := rec2.Body.String(); got != `<pre>[Custom App] ERR 500</pre>` {
		t.Fatalf("registered style output = %q", got)
	}

	// Unknown style falls back to default layout.
	fallbackRouter := gin.New()
	errorui.New(errorui.Config{Style: "does-not-exist"}).Register(fallbackRouter)
	rec3 := httptest.NewRecorder()
	fallbackRouter.ServeHTTP(rec3, httptest.NewRequest(http.MethodGet, "/errors/404", nil))
	if !strings.Contains(rec3.Body.String(), "id=\"error-page\"") {
		t.Fatalf("unknown style did not fall back to default layout")
	}
}

func TestEngineFallbackWhenUIRenderFails(t *testing.T) {
	failingUI := ui.Func(func(_ context.Context, _ io.Writer, _ ui.Page) error {
		return errors.New("render boom")
	})
	router := gin.New()
	engine.New(engine.Config{UI: failingUI}).Register(router)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/errors/500", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "500 Something went wrong") {
		t.Fatalf("fallback body = %q, want plain text status", rec.Body.String())
	}
}
