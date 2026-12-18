// Package ui:
//
//	ui.Register("mine", ui.Func(func(ctx context.Context, w io.Writer, p ui.Page) error { ... }))
package ui

import (
	"context"
	"io"
	"sort"
	"strings"
	"sync"
)

// DefaultStyle is the built-in style name used when no style is specified.
const DefaultStyle = "default"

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
	AppName     string
	Brand       string
}

// UI renders a Page into an output writer.
// Each style/layout folder implements this interface independently.
type UI interface {
	Render(ctx context.Context, w io.Writer, page Page) error
}

// Func adapts a render function to the UI interface.
type Func func(ctx context.Context, w io.Writer, page Page) error

// Render calls f(ctx, w, page).
func (f Func) Render(ctx context.Context, w io.Writer, page Page) error {
	return f(ctx, w, page)
}

var (
	registryMu sync.RWMutex
	registry   = make(map[string]UI)
)

func normalizeStyleName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Register registers a named UI layout so it can be selected via Config.Style.
func Register(name string, layout UI) {
	key := normalizeStyleName(name)
	if key == "" || layout == nil {
		return
	}
	registryMu.Lock()
	registry[key] = layout
	registryMu.Unlock()
}

// Get looks up a registered UI layout by style name.
func Get(name string) (UI, bool) {
	key := normalizeStyleName(name)
	if key == "" {
		key = DefaultStyle
	}
	registryMu.RLock()
	layout, ok := registry[key]
	registryMu.RUnlock()
	return layout, ok
}

// Styles returns the sorted names of all registered UI layouts.
func Styles() []string {
	registryMu.RLock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	registryMu.RUnlock()
	sort.Strings(names)
	return names
}
