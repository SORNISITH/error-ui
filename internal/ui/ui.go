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

// DefaultStyle [Public]: name of the built-in style.
const DefaultStyle = "default"

// Page [Public]: content of an error page.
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
	Scale       float64
}

// UI [Interface]: renders an error page.
type UI interface {
	Render(ctx context.Context, w io.Writer, page Page) error
}

// Func [Public]: function used as a UI.
type Func func(ctx context.Context, w io.Writer, page Page) error

// Render [Public]: calls the function.
func (f Func) Render(ctx context.Context, w io.Writer, page Page) error {
	return f(ctx, w, page)
}

var (
	registryMu sync.RWMutex
	registry   = make(map[string]UI)
)

// normalizeStyleName [Private]: trims and lowercases a style name.
func normalizeStyleName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Register [Public]: adds a named UI.
func Register(name string, layout UI) {
	key := normalizeStyleName(name)
	if key == "" || layout == nil {
		return
	}
	registryMu.Lock()
	registry[key] = layout
	registryMu.Unlock()
}

// Get [Public]: returns the UI with this name.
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

// Styles [Public]: returns the names of all styles.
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
