package main

import (
	"compress/gzip"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/accordbible/web/internal/ai"
	"github.com/accordbible/web/internal/api"
	"github.com/accordbible/web/internal/config"
	"github.com/accordbible/web/internal/db"
	"github.com/gorilla/websocket"
)

//go:embed all:frontend/dist
var embeddedFrontend embed.FS

// WebServer serves the AccordBible Web SPA, multi-tenant stateless RPC API,
// developer-gated AccordBible Agents WebSocket/RPC, per-user Google Drive notes sync,
// media files, and REST /api endpoints.
type WebServer struct {
	cfg      WebConfig
	baseApp  *App
	events   *eventBus
	upgrader websocket.Upgrader
	limiter  *ipRateLimiter
	spaFS    fs.FS
}

func NewWebServer(cfg WebConfig, baseApp *App) *WebServer {
	if baseApp.events == nil {
		baseApp.events = newEventBus()
	}
	sub, _ := fs.Sub(embeddedFrontend, "frontend/dist")
	return &WebServer{
		cfg:     cfg,
		baseApp: baseApp,
		events:  baseApp.events,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		limiter: newIPRateLimiter(cfg.RateLimitPerMin),
		spaFS:   sub,
	}
}

// agentOnlyMethods require a valid X-AccordBible-Agent-Token (developer only).
var agentOnlyMethods = map[string]bool{
	"GetWorkspaceBackends":  true,
	"GetAgentBackends":      true,
	"GetAgentCatalog":       true,
	"ClearAgentSession":     true,
	"RunAgentLookup":        true,
	"StreamWorkspacePrompt": true,
	"CancelAIChat":          true,
	"GetMCPTools":           true,
	"StreamAIChat":          true,
	"ListWorkspaceFiles":    true,
	"ReadWorkspaceFile":     true,
	"ReadAgentFileLink":     true,
	"ResolveAgentLink":      true,
	"SaveWorkspaceFile":     true,
	"DeleteWorkspaceFile":   true,
	"RenameWorkspaceFile":   true,
	"RevealWorkspaceFile":   true,
	"ExportWorkspaceFile":   true,
}

// serverManagedMethods are disabled on public web because the server manages data/settings.
var serverManagedMethods = map[string]bool{
	"PrepareLibrary":           true,
	"InstallDataModule":        true,
	"UninstallDataModule":      true,
	"InstallBibleAudio":        true,
	"DeleteBibleAudio":         true,
	"SaveDeveloperDataToken":   true,
	"VerifyDeveloperDataToken": true,
	"ApplyAppUpdate":           true,
	"ConnectGoogleDrive":       true,
	"DisconnectGoogleDrive":    true,
	"SyncNotesNow":             true,
}

// clientHandledMethods are persisted in browser localStorage/IndexedDB rather than server disk.
var clientHandledMethods = map[string]bool{
	"SaveSettings":  true,
	"ResetSettings": true,
}

type requestAccess struct {
	CustomData    bool
	AgentAccess   bool
	IsDeveloper   bool
	AllAgents     bool
	AllowedAgents map[string]bool
}

func (a requestAccess) AllowsBackend(id string) bool {
	if !a.AgentAccess {
		return false
	}
	if a.AllAgents {
		return true
	}
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return len(a.AllowedAgents) > 0
	}
	return a.AllowedAgents[id]
}

func (s *WebServer) hasValidCustomToken(r *http.Request) bool {
	tok := strings.TrimSpace(r.Header.Get("X-AccordBible-Custom-Token"))
	if tok == "" {
		tok = strings.TrimSpace(r.URL.Query().Get("custom_token"))
	}
	if tok == "" {
		tok = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	return s.cfg.CheckCustomToken(tok)
}

func (s *WebServer) hasValidDeveloperToken(r *http.Request) bool {
	tok := strings.TrimSpace(r.Header.Get("X-AccordBible-Agent-Token"))
	if tok == "" {
		if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(auth, "Bearer ") {
			tok = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}
	}
	if tok == "" {
		tok = strings.TrimSpace(r.URL.Query().Get("agent_token"))
	}
	if tok == "" {
		tok = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	return s.cfg.CheckAgentToken(tok)
}

func (s *WebServer) accessForRequest(r *http.Request) requestAccess {
	// Local open mode: when both custom_access_token and developer_access_token are empty, grant full access.
	if s.cfg.IsLocalOpenMode() {
		return requestAccess{
			CustomData:  true,
			AgentAccess: true,
			IsDeveloper: true,
			AllAgents:   true,
		}
	}
	hasDev := s.hasValidDeveloperToken(r)
	hasCustom := s.hasValidCustomToken(r)
	acc := requestAccess{
		CustomData:  hasDev || hasCustom,
		IsDeveloper: hasDev,
	}
	allowed := map[string]bool{}
	addList := func(list []string) {
		for _, item := range list {
			id := strings.ToLower(strings.TrimSpace(item))
			if id == "" {
				continue
			}
			if id == "*" || id == "all" {
				acc.AllAgents = true
				return
			}
			allowed[id] = true
		}
	}
	if hasDev {
		if len(s.cfg.DeveloperAccessAgents) == 0 {
			acc.AllAgents = true
		} else {
			addList(s.cfg.DeveloperAccessAgents)
		}
	}
	if hasCustom && !acc.AllAgents {
		addList(s.cfg.CustomAccessAgents)
	}
	if len(allowed) > 0 {
		acc.AllowedAgents = allowed
	}
	acc.AgentAccess = acc.AllAgents || len(allowed) > 0
	return acc
}

func (s *WebServer) isCustomAuthorized(r *http.Request) bool {
	return s.accessForRequest(r).CustomData
}

func (s *WebServer) isAgentAuthorized(r *http.Request) bool {
	return s.accessForRequest(r).AgentAccess
}

func (s *WebServer) parseRequestSettings(r *http.Request) *config.UserSettings {
	hdr := strings.TrimSpace(r.Header.Get("X-AccordBible-Settings"))
	if hdr == "" {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(hdr)
	if err != nil {
		raw, err = base64.RawURLEncoding.DecodeString(hdr)
		if err != nil {
			return nil
		}
	}
	defaults := config.DefaultUserSettings()
	if err := json.Unmarshal(raw, &defaults); err != nil {
		return nil
	}
	// Never trust client-supplied server secrets or outbound remote agent URLs (SSRF guard).
	defaults.DeveloperDataToken = ""
	defaults.GoogleClientID = ""
	defaults.GoogleClientSecret = ""
	defaults.GoogleRedirectURI = ""
	defaults.RemoteAgentURL = ""
	defaults.RemoteAgentToken = ""
	defaults.RemoteAgentWorkspace = ""
	return &defaults
}

func (s *WebServer) workspaceForAccess(acc requestAccess) (dir string, scope string) {
	if acc.IsDeveloper {
		return filepath.Join(s.baseApp.cfg.UserDir, "agentic-workspace"), "developer"
	}
	return filepath.Join(s.baseApp.cfg.UserDir, "agentic-workspace-custom"), "custom"
}

func (s *WebServer) appForRequest(r *http.Request) *App {
	acc := s.accessForRequest(r)
	userSettings := s.parseRequestSettings(r)
	reqCfg := s.baseApp.cfg.ForWebRequest(userSettings, acc.CustomData)
	cloned := *s.baseApp
	cloned.cfg = reqCfg
	cloned.apiEngine = api.NewEngine(reqCfg)
	cloned.agentWorkspaceDir, cloned.agentScope = s.workspaceForAccess(acc)
	return &cloned
}

func (s *WebServer) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path

		// Health check (unthrottled).
		if p == "/health" {
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "ok",
				"app":    "AccordBible Web",
			})
			return
		}

		// Google Drive per-user OAuth & notes sync.
		switch p {
		case "/auth/google/status":
			s.handleGoogleStatus(w, r)
			return
		case "/auth/google/login":
			s.handleGoogleLogin(w, r)
			return
		case "/auth/google/callback", "/auth":
			s.handleGoogleCallback(w, r)
			return
		case "/auth/google/logout":
			s.handleGoogleLogout(w, r)
			return
		case "/api/notes/drive/sync":
			s.handleWebDriveSync(w, r)
			return
		case "/api/web/capabilities":
			_, gConnected := s.readDriveToken(r)
			acc := s.accessForRequest(r)
			agentEnabled := s.cfg.IsLocalOpenMode() ||
				strings.TrimSpace(s.cfg.AgentToken) != "" ||
				(strings.TrimSpace(s.cfg.CustomToken) != "" && len(s.cfg.CustomAccessAgents) > 0)
			writeJSON(w, http.StatusOK, map[string]any{
				"is_web":              true,
				"local_open_mode":     s.cfg.IsLocalOpenMode(),
				"custom_authorized":   acc.CustomData,
				"agent_enabled":       agentEnabled,
				"agent_authorized":    acc.AgentAccess,
				"google_configured":   s.cfg.GoogleConfigured(),
				"google_connected":    gConnected,
				"google_redirect_uri": s.googleRedirectURI(r),
			})
			return
		}

		// WebSocket event stream (developer-token gated for AccordBible Agents).
		if p == "/events" {
			s.handleEventsWS(w, r)
			return
		}

		// REST API endpoints.
		if p == "/api/data" {
			if !s.limiter.allow(clientIP(r)) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			s.handleAPIData(w, r)
			return
		}
		if p == "/api" {
			if !s.limiter.allow(clientIP(r)) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			s.handleAPIPlain(w, r)
			return
		}

		// RPC endpoint.
		if strings.HasPrefix(p, "/rpc/") {
			if !s.limiter.allow(clientIP(r)) {
				writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "rate limit exceeded"})
				return
			}
			s.handleRPC(w, r)
			return
		}

		// Media & temporary export downloads.
		if s.serveMedia(w, r, p) {
			return
		}

		// Embedded Vue 3 SPA with Gzip + Cache-Control.
		s.serveSPA(w, r)
	})
}

func (s *WebServer) handleEventsWS(w http.ResponseWriter, r *http.Request) {
	acc := s.accessForRequest(r)
	if !acc.AgentAccess {
		http.Error(w, "developer agent token required", http.StatusForbidden)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	_, scope := s.workspaceForAccess(acc)
	ch := s.events.SubscribeScope(scope)
	defer s.events.Unsubscribe(ch)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
		}
	}
}

func (s *WebServer) handleRPC(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-AccordBible-Agent-Token, X-AccordBible-Custom-Token, X-AccordBible-Settings")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	methodName := strings.TrimPrefix(r.URL.Path, "/rpc/")
	if methodName == "" || strings.Contains(methodName, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid method name"})
		return
	}

	if clientHandledMethods[methodName] {
		writeJSON(w, http.StatusOK, map[string]any{"result": nil})
		return
	}
	if serverManagedMethods[methodName] {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "this action is managed by the server in web mode"})
		return
	}
	access := s.accessForRequest(r)
	if agentOnlyMethods[methodName] {
		if !access.AgentAccess {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Access token required for AccordBible Agents"})
			return
		}
	}

	var rawArgs []json.RawMessage
	body, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &rawArgs); err != nil {
			var wrapped struct {
				Args []json.RawMessage `json:"args"`
			}
			if err2 := json.Unmarshal(body, &wrapped); err2 == nil {
				rawArgs = wrapped.Args
			} else {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON args: " + err.Error()})
				return
			}
		}
	}

	// Enforce per-tier agent backend allowlist on backend-targeted RPCs.
	if agentOnlyMethods[methodName] && !access.AllAgents {
		backendArgIdx := -1
		switch methodName {
		case "GetAgentCatalog", "ClearAgentSession":
			backendArgIdx = 0
		case "StreamWorkspacePrompt":
			backendArgIdx = 1
		}
		if backendArgIdx >= 0 && backendArgIdx < len(rawArgs) {
			var requestedBackend string
			if json.Unmarshal(rawArgs[backendArgIdx], &requestedBackend) == nil && !access.AllowsBackend(requestedBackend) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": fmt.Sprintf("Agent %q is not permitted for your access token", requestedBackend)})
				return
			}
		}
	}

	// TTS routing by host/client origin:
	// - Loopback (localhost / 127.0.0.1 / ::1): wav -> native -> web
	// - LAN (192.x.x.x): wav -> web (never native host speaker)
	// - Remote/public: web only (never wav or native)
	if methodName == "SpeakEnglish" || methodName == "SpeakChinese" || methodName == "SpeakOriginal" {
		switch ttsAccessMode(r) {
		case ttsModeRemote:
			writeJSON(w, http.StatusOK, map[string]any{
				"result": map[string]any{
					"mode":   "web",
					"engine": "web",
				},
			})
			return
		case ttsModeLAN:
			methodName += "WAVOnly"
		}
	}

	// All methods run on the request-scoped App clone, which shares aiClient and events
	// pointers with baseApp while isolating per-request settings and agentWorkspaceDir/agentScope.
	target := s.appForRequest(r)

	m := reflect.ValueOf(target).MethodByName(methodName)
	if !m.IsValid() {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": fmt.Sprintf("unknown method %q", methodName)})
		return
	}
	mt := m.Type()
	in := make([]reflect.Value, mt.NumIn())
	for i := 0; i < mt.NumIn(); i++ {
		argType := mt.In(i)
		if i >= len(rawArgs) || len(rawArgs[i]) == 0 || string(rawArgs[i]) == "null" {
			in[i] = reflect.Zero(argType)
			continue
		}
		ptr := reflect.New(argType)
		if err := json.Unmarshal(rawArgs[i], ptr.Interface()); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": fmt.Sprintf("invalid arg %d for %s: %v", i, methodName, err),
			})
			return
		}
		in[i] = ptr.Elem()
	}

	out := m.Call(in)
	switch len(out) {
	case 0:
		writeJSON(w, http.StatusOK, map[string]any{"result": nil})
	case 1:
		if err, ok := out[0].Interface().(error); ok {
			if err != nil {
				writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"result": nil})
			return
		}
		res := out[0].Interface()
		if !access.AllAgents {
			switch methodName {
			case "GetAgentBackends":
				if list, ok := res.([]ai.AgentBackend); ok {
					filtered := make([]ai.AgentBackend, 0, len(list))
					for _, b := range list {
						if access.AllowsBackend(b.ID) {
							filtered = append(filtered, b)
						}
					}
					res = filtered
				}
			case "GetWorkspaceBackends":
				if mMap, ok := res.(map[string]string); ok {
					filtered := make(map[string]string, len(mMap))
					for k, v := range mMap {
						if access.AllowsBackend(k) {
							filtered[k] = v
						}
					}
					res = filtered
				}
			}
		}
		if pStr, ok := res.(string); ok && strings.HasPrefix(pStr, webExportRoot+string(os.PathSeparator)) {
			if rel, err := filepath.Rel(webExportRoot, pStr); err == nil && !strings.HasPrefix(rel, "..") {
				res = "/exports/" + filepath.ToSlash(rel)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": res})
	case 2:
		if err, ok := out[1].Interface().(error); ok && err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
			return
		}
		res := out[0].Interface()
		if !access.AllAgents {
			switch methodName {
			case "GetAgentBackends":
				if list, ok := res.([]ai.AgentBackend); ok {
					filtered := make([]ai.AgentBackend, 0, len(list))
					for _, b := range list {
						if access.AllowsBackend(b.ID) {
							filtered = append(filtered, b)
						}
					}
					res = filtered
				}
			case "GetWorkspaceBackends":
				if mMap, ok := res.(map[string]string); ok {
					filtered := make(map[string]string, len(mMap))
					for k, v := range mMap {
						if access.AllowsBackend(k) {
							filtered[k] = v
						}
					}
					res = filtered
				}
			}
		}
		if pStr, ok := res.(string); ok && strings.HasPrefix(pStr, webExportRoot+string(os.PathSeparator)) {
			if rel, err := filepath.Rel(webExportRoot, pStr); err == nil && !strings.HasPrefix(rel, "..") {
				res = "/exports/" + filepath.ToSlash(rel)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": res})
	default:
		vals := make([]any, len(out))
		for i, v := range out {
			vals[i] = v.Interface()
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": vals})
	}
}

func (s *WebServer) handleAPIData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("query")
	if q == "" {
		q = r.URL.Query().Get("q")
	}
	if strings.TrimSpace(q) == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}
	app := s.appForRequest(r)
	lang := r.URL.Query().Get("language")
	if lang == "" {
		lang = app.cfg.GetSettings().UiLanguage
	}
	custom := app.cfg.IsCustomAuthorized()
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"custom":  custom,
		"content": app.apiEngine.Execute(q, lang, custom),
	})
}

func (s *WebServer) handleAPIPlain(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		q = r.URL.Query().Get("query")
	}
	app := s.appForRequest(r)
	lang := r.URL.Query().Get("language")
	if lang == "" {
		lang = app.cfg.GetSettings().UiLanguage
	}
	res := app.apiEngine.Execute(q, lang, app.cfg.IsCustomAuthorized())
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(res))
}

func (s *WebServer) serveMedia(w http.ResponseWriter, r *http.Request, p string) bool {
	app := s.baseApp
	customOK := s.isCustomAuthorized(r)
	switch {
	case strings.HasPrefix(p, "/ahb_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "AHB", "default"), strings.TrimPrefix(p, "/ahb_audio/"), true)
	case strings.HasPrefix(p, "/agnt_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "AGNT", "default"), strings.TrimPrefix(p, "/agnt_audio/"), true)
	case strings.HasPrefix(p, "/arlxx_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX", "default"), strings.TrimPrefix(p, "/arlxx_audio/"), true)
	case strings.HasPrefix(p, "/arlxx_a_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX-a", "default"), strings.TrimPrefix(p, "/arlxx_a_audio/"), true)
	case strings.HasPrefix(p, "/bhs5_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "BHS5", "default"), strings.TrimPrefix(p, "/bhs5_audio/"), true)
	case strings.HasPrefix(p, "/ognt_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "OGNT", "default"), strings.TrimPrefix(p, "/ognt_audio/"), true)
	case strings.HasPrefix(p, "/lxx_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX", "default"), strings.TrimPrefix(p, "/lxx_audio/"), true)
	case strings.HasPrefix(p, "/lxx_a_audio/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX-a", "default"), strings.TrimPrefix(p, "/lxx_a_audio/"), true)
	case strings.HasPrefix(p, "/audio/"):
		rel := strings.TrimPrefix(p, "/audio/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			var base string
			switch parts[0] {
			case "AHB", "AGNT", "ARLXX", "ARLXX-a", "BHS5", "OGNT", "LXX", "LXX-a":
				base = filepath.Join(app.cfg.DataDir, "audio", "bibles", parts[0], "default")
			default:
				base = app.cfg.Audio[parts[0]]
				if base == "" && customOK {
					base = app.cfg.AudioCustom[parts[0]]
				}
			}
			if base != "" {
				return serveSafeFile(w, r, base, parts[1], true)
			}
		}
	case strings.HasPrefix(p, "/podcast/"):
		rel := strings.TrimPrefix(p, "/podcast/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			if base := app.cfg.Podcasts[parts[0]]; base != "" {
				return serveSafeFile(w, r, base, parts[1], true)
			}
		}
	case strings.HasPrefix(p, "/timelines/"):
		return serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "books", "Timelines"), strings.TrimPrefix(p, "/timelines/"), true)
	case strings.HasPrefix(p, "/bookmedia/"):
		rel := strings.TrimPrefix(p, "/bookmedia/")
		bases := []string{filepath.Join(app.cfg.DataDir, "books")}
		if customOK {
			bases = append(bases, filepath.Join(app.cfg.CustomDir, "books"))
		}
		for _, base := range bases {
			if serveSafeFile(w, r, base, rel, true) {
				return true
			}
		}
	case strings.HasPrefix(p, "/exports/"):
		rel := strings.TrimPrefix(p, "/exports/")
		clean := filepath.Clean(filepath.FromSlash(rel))
		if clean == "." || strings.HasPrefix(clean, "..") {
			return false
		}
		fp := filepath.Join(webExportRoot, clean)
		if !strings.HasPrefix(fp, webExportRoot+string(os.PathSeparator)) {
			return false
		}
		if info, err := os.Stat(fp); err == nil && !info.IsDir() {
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(fp)))
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/maptile/"):
		return app.serveMapTile(w, r)
	case strings.HasPrefix(p, "/dbimage/"):
		rel := strings.TrimPrefix(p, "/dbimage/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			imgDB := filepath.Join(app.cfg.DataDir, "images.sqlite")
			if blob, err := db.FetchImageBlob(imgDB, parts[0], parts[1]); err == nil && len(blob) > 0 {
				w.Header().Set("Cache-Control", "public, max-age=86400")
				w.Header().Set("Content-Type", http.DetectContentType(blob))
				_, _ = w.Write(blob)
				return true
			}
		}
	}
	return false
}

func serveSafeFile(w http.ResponseWriter, r *http.Request, baseDir, rel string, cacheable bool) bool {
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || strings.HasPrefix(clean, "..") {
		return false
	}
	baseDir = filepath.Clean(baseDir)
	fp := filepath.Join(baseDir, clean)
	if !strings.HasPrefix(fp, baseDir+string(os.PathSeparator)) {
		return false
	}
	info, err := os.Stat(fp)
	if err != nil || info.IsDir() {
		return false
	}
	if cacheable {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	http.ServeFile(w, r, fp)
	return true
}

func (s *WebServer) serveSPA(w http.ResponseWriter, r *http.Request) {
	if s.spaFS == nil {
		http.NotFound(w, r)
		return
	}
	reqPath := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
	if reqPath == "" || reqPath == "." {
		reqPath = "index.html"
	}
	data, err := fs.ReadFile(s.spaFS, reqPath)
	if err != nil {
		// SPA fallback to index.html for client-side routes.
		reqPath = "index.html"
		data, err = fs.ReadFile(s.spaFS, reqPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	if strings.HasPrefix(reqPath, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else if reqPath == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	}
	ct := mimeByExt(reqPath)
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && shouldGzip(reqPath) && len(data) > 1024 {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		gz := gzip.NewWriter(w)
		_, _ = gz.Write(data)
		_ = gz.Close()
		return
	}
	_, _ = w.Write(data)
}

func mimeByExt(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json", ".webmanifest":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".ttf":
		return "font/ttf"
	default:
		return ""
	}
}

func shouldGzip(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".html", ".js", ".mjs", ".css", ".json", ".svg", ".webmanifest":
		return true
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type ttsAccessKind int

const (
	ttsModeRemote ttsAccessKind = iota
	ttsModeLAN
	ttsModeLoopback
)

// ttsAccessMode classifies a request for server-side TTS:
// - ttsModeLoopback: localhost / 127.0.0.1 / ::1 on both Host and client IP (wav -> native -> web)
// - ttsModeLAN: 192.x.x.x on Host or client IP with no external origin (wav -> web, never native)
// - ttsModeRemote: any other host or client IP (web only)
func ttsAccessMode(r *http.Request) ttsAccessKind {
	if r == nil {
		return ttsModeRemote
	}
	if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
		if classifyHostName(xfh) == ttsModeRemote {
			return ttsModeRemote
		}
	}
	hostKind := classifyHostName(r.Host)
	if hostKind == ttsModeRemote {
		return ttsModeRemote
	}
	ipKind := classifyClientIP(clientIP(r))
	if ipKind == ttsModeRemote {
		return ttsModeRemote
	}
	if hostKind == ttsModeLAN || ipKind == ttsModeLAN {
		return ttsModeLAN
	}
	return ttsModeLoopback
}

func classifyHostName(raw string) ttsAccessKind {
	h := strings.TrimSpace(raw)
	if host, _, err := net.SplitHostPort(h); err == nil {
		h = host
	}
	h = strings.ToLower(strings.Trim(h, "[]"))
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return ttsModeLoopback
	}
	if strings.HasPrefix(h, "192.") && net.ParseIP(h) != nil {
		return ttsModeLAN
	}
	return ttsModeRemote
}

func classifyClientIP(raw string) ttsAccessKind {
	s := strings.Trim(strings.TrimSpace(raw), "[]")
	ip := net.ParseIP(s)
	if ip == nil {
		return ttsModeRemote
	}
	if ip.IsLoopback() {
		return ttsModeLoopback
	}
	if strings.HasPrefix(s, "192.") {
		return ttsModeLAN
	}
	return ttsModeRemote
}

type ipRateLimiter struct {
	mu      sync.Mutex
	limit   int
	buckets map[string]*ipBucket
}

type ipBucket struct {
	count int
	reset time.Time
}

func newIPRateLimiter(perMin int) *ipRateLimiter {
	if perMin <= 0 {
		perMin = 240
	}
	return &ipRateLimiter{limit: perMin, buckets: map[string]*ipBucket{}}
}

func (l *ipRateLimiter) allow(ip string) bool {
	if l == nil || l.limit <= 0 {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buckets) > 4096 {
		for k, b := range l.buckets {
			if now.After(b.reset) {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[ip]
	if !ok || now.After(b.reset) {
		l.buckets[ip] = &ipBucket{count: 1, reset: now.Add(time.Minute)}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}
