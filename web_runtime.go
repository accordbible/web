package main

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type eventMessage struct {
	Event string `json:"event"`
	Args  []any  `json:"args"`
}

type eventBus struct {
	mu      sync.RWMutex
	clients map[chan eventMessage]string // value is scope: "", "developer", or "custom"
}

func newEventBus() *eventBus {
	return &eventBus{
		clients: map[chan eventMessage]string{},
	}
}

func (b *eventBus) Subscribe() chan eventMessage {
	return b.SubscribeScope("")
}

func (b *eventBus) SubscribeScope(scope string) chan eventMessage {
	ch := make(chan eventMessage, 64)
	b.mu.Lock()
	b.clients[ch] = strings.TrimSpace(scope)
	b.mu.Unlock()
	return ch
}

func (b *eventBus) Unsubscribe(ch chan eventMessage) {
	b.mu.Lock()
	delete(b.clients, ch)
	b.mu.Unlock()
	close(ch)
}

func (b *eventBus) Emit(event string, args ...any) {
	b.EmitScoped("", event, args...)
}

func (b *eventBus) EmitScoped(scope, event string, args ...any) {
	msg := eventMessage{Event: event, Args: args}
	scope = strings.TrimSpace(scope)
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch, clientScope := range b.clients {
		if scope != "" && clientScope != "" && clientScope != scope {
			continue
		}
		select {
		case ch <- msg:
		default:
		}
	}
}

func (a *App) emit(event string, args ...any) {
	if a.events != nil {
		if event == "workspace:event" && strings.TrimSpace(a.agentScope) != "" {
			a.events.EmitScoped(a.agentScope, event, args...)
			return
		}
		a.events.Emit(event, args...)
	}
}

func (a *App) openExternalURL(rawURL string) {
	a.emit("open-url", rawURL)
}

// webExportRoot stores short-lived export downloads (cleaned up automatically).
var webExportRoot = func() string {
	dir, err := os.MkdirTemp("", "accordbible-web-exports-*")
	if err != nil {
		return filepath.Join(os.TempDir(), "accordbible-web-exports")
	}
	return dir
}()

// uniqueExportPath creates a unique temporary file path for a browser download
// (auto-expired after 15 minutes so server disk stays clean).
func (a *App) uniqueExportPath(filename string) string {
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == ".." {
		name = "export.bin"
	}
	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	tok := hex.EncodeToString(buf)
	dir := filepath.Join(webExportRoot, tok)
	_ = os.MkdirAll(dir, 0o755)
	full := filepath.Join(dir, name)
	time.AfterFunc(15*time.Minute, func() {
		_ = os.RemoveAll(dir)
	})
	return full
}

func (a *App) notifyExport(path string) {
	if path == "" {
		return
	}
	rel, err := filepath.Rel(webExportRoot, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	urlPath := "/exports/" + filepath.ToSlash(rel)
	a.emit("export-ready", map[string]string{
		"url":      urlPath,
		"filename": filepath.Base(path),
	})
}

func (a *App) SetMediaBaseURL(url string) {
	a.mediaBaseURL = strings.TrimRight(strings.TrimSpace(url), "/")
}

func (a *App) rewriteMediaURLs(html string) string {
	if a.mediaBaseURL == "" || html == "" {
		return html
	}
	for _, prefix := range []string{
		"/dbimage/",
		"/bookmedia/",
		"/ahb_audio/",
		"/agnt_audio/",
		"/arlxx_audio/",
		"/arlxx_a_audio/",
		"/bhs5_audio/",
		"/ognt_audio/",
		"/lxx_audio/",
		"/lxx_a_audio/",
		"/timelines/",
		"/audio/",
		"/podcast/",
	} {
		html = strings.ReplaceAll(html, `src="`+prefix, `src="`+a.mediaBaseURL+prefix)
		html = strings.ReplaceAll(html, `src='`+prefix, `src='`+a.mediaBaseURL+prefix)
	}
	return html
}

func (a *App) CheckAppUpdate() map[string]any {
	return map[string]any{
		"available": false,
		"state":     "web",
	}
}

func (a *App) ApplyAppUpdate() string {
	return "Updates are managed by the server administrator."
}
