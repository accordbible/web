package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/accordbible/web/internal/config"
)

func TestWebServerTokenGatingAndIsolation(t *testing.T) {
	dir := t.TempDir()
	cfg := WebConfig{
		Host:                  "127.0.0.1",
		Port:                  33377,
		DataRoot:              dir,
		CustomToken:           "secret-custom",
		CustomAccessAgents:    []string{"agy", "codex"},
		AgentToken:            "secret-agent",
		DeveloperAccessAgents: []string{"agy", "codex", "grok", "claude"},
		SessionSecret:         "0123456789abcdef0123456789abcdef",
		RateLimitPerMin:       1000,
	}
	app := NewAppWithBaseDir(dir)
	srv := NewWebServer(cfg, app)
	h := srv.Handler()

	// 1. Health check
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/health status = %d", rec.Code)
	}

	// 2. Agent RPC blocked without developer token
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/rpc/GetAgentBackends", bytes.NewReader([]byte("[]"))))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GetAgentBackends without token = %d, want 403", rec.Code)
	}

	// 3. Agent RPC allowed with valid developer token
	req := httptest.NewRequest(http.MethodPost, "/rpc/GetAgentBackends", bytes.NewReader([]byte("[]")))
	req.Header.Set("X-AccordBible-Agent-Token", "secret-agent")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GetAgentBackends with token = %d, want 200", rec.Code)
	}

	// 4. Server-managed download RPC blocked on public web
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/rpc/PrepareLibrary", bytes.NewReader([]byte("[]"))))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("PrepareLibrary = %d, want 403", rec.Code)
	}

	// 5. Per-request custom token isolation + settings isolation
	reqNoTok := httptest.NewRequest(http.MethodGet, "/api/web/capabilities", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqNoTok)
	var cap1 map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &cap1)
	if cap1["custom_authorized"] != false || cap1["agent_authorized"] != false {
		t.Fatalf("unexpected caps without tokens: %+v", cap1)
	}

	reqWithTok := httptest.NewRequest(http.MethodGet, "/api/web/capabilities", nil)
	reqWithTok.Header.Set("X-AccordBible-Custom-Token", "secret-custom")
	reqWithTok.Header.Set("X-AccordBible-Agent-Token", "secret-agent")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqWithTok)
	var cap2 map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &cap2)
	if cap2["custom_authorized"] != true || cap2["agent_authorized"] != true {
		t.Fatalf("unexpected caps with tokens: %+v", cap2)
	}

	// 6. Per-request settings header does not mutate baseApp
	s := config.DefaultUserSettings()
	s.UiLanguage = "tc"
	raw, _ := json.Marshal(s)
	reqSet := httptest.NewRequest(http.MethodPost, "/rpc/GetSettings", bytes.NewReader([]byte("[]")))
	reqSet.Header.Set("X-AccordBible-Settings", base64.StdEncoding.EncodeToString(raw))
	perReqApp := srv.appForRequest(reqSet)
	if perReqApp.cfg.GetSettings().UiLanguage != "tc" {
		t.Fatalf("per-request lang = %q, want tc", perReqApp.cfg.GetSettings().UiLanguage)
	}
	if app.cfg.GetSettings().UiLanguage == "tc" {
		t.Fatalf("baseApp settings were mutated!")
	}

	// 7. Encrypted Google Drive cookie round-trip
	inTok := driveCookieToken{AccessToken: "at", RefreshToken: "rt", ExpiryUnix: 9999999999}
	sealed, err := srv.sealCookieValue(inTok)
	if err != nil {
		t.Fatal(err)
	}
	var outTok driveCookieToken
	if err := srv.openCookieValue(sealed, &outTok); err != nil {
		t.Fatal(err)
	}
	if outTok != inTok {
		t.Fatalf("cookie roundtrip mismatch: %+v != %+v", outTok, inTok)
	}
}

func TestSelectAudioChoicesForSync(t *testing.T) {
	choices := []map[string]any{
		{"label": "NET (American accent; verse-by-verse)", "module": "NET", "installed": false},
		{"label": "NET (British accent; verse-by-verse)", "module": "NET", "installed": false},
		{"label": "BBE (British accent; verse-by-verse)", "module": "BBE", "installed": false},
		{"label": "CUV (Cantonese; verse-by-verse)", "module": "CUV", "installed": false},
		{"label": "CUVs (Mandarin; verse-by-verse)", "module": "CUVs", "installed": false},
		{"label": "RCUV (Cantonese; verse-by-verse)", "module": "RCUV", "installed": false, "custom": true},
		{"label": "RCUV (Mandarin; verse-by-verse)", "module": "RCUV", "installed": false, "custom": true},
		{"label": "AHGB (Hebrew & Greek; slow; verse-by-verse)", "module": "AHGB", "installed": false},
		{"label": "AHGB (Hebrew & Greek; fast; verse-by-verse)", "module": "AHGB", "installed": false},
	}

	// Default: american + mandarin + normal/fast speed + all modules
	cfg := defaultWebConfig()
	got := selectAudioChoicesForSync(choices, cfg)
	labels := make([]string, 0, len(got))
	for _, ch := range got {
		labels = append(labels, ch["label"].(string))
	}
	want := []string{
		"NET (American accent; verse-by-verse)",
		"BBE (British accent; verse-by-verse)",
		"CUV (Cantonese; verse-by-verse)",
		"CUVs (Mandarin; verse-by-verse)",
		"RCUV (Mandarin; verse-by-verse)",
		"AHGB (Hebrew & Greek; fast; verse-by-verse)",
	}
	if len(labels) != len(want) {
		t.Fatalf("default got %v, want %v", labels, want)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Fatalf("default[%d] = %q, want %q", i, labels[i], want[i])
		}
	}

	// British + Cantonese + allowlist
	cfg.AudioEnglishAccent = "british"
	cfg.AudioChineseAccent = "cantonese"
	cfg.AudioModules = []string{"NET", "RCUV", "AHGB"}
	got2 := selectAudioChoicesForSync(choices, cfg)
	want2 := []string{
		"NET (British accent; verse-by-verse)",
		"RCUV (Cantonese; verse-by-verse)",
		"AHGB (Hebrew & Greek; fast; verse-by-verse)",
	}
	if len(got2) != len(want2) {
		t.Fatalf("filtered got %d items, want %d", len(got2), len(want2))
	}
	for i := range want2 {
		if got2[i]["label"] != want2[i] {
			t.Fatalf("filtered[%d] = %q, want %q", i, got2[i]["label"], want2[i])
		}
	}
}

func TestTwoTierAgentAndLocalOpenAccess(t *testing.T) {
	dir := t.TempDir()
	cfg := WebConfig{
		Host:                  "127.0.0.1",
		Port:                  33377,
		DataRoot:              dir,
		CustomToken:           "cust-tok",
		CustomAccessAgents:    []string{"agy", "codex"},
		AgentToken:            "dev-tok",
		DeveloperAccessAgents: []string{"agy", "codex", "grok", "claude"},
		SessionSecret:         "0123456789abcdef0123456789abcdef",
		RateLimitPerMin:       1000,
	}
	app := NewAppWithBaseDir(dir)
	h := NewWebServer(cfg, app).Handler()

	// 1. Custom Access Token: gets data_custom + only agy/codex + workspace files
	req := httptest.NewRequest(http.MethodPost, "/rpc/GetAgentBackends", bytes.NewReader([]byte("[]")))
	req.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom GetAgentBackends = %d, want 200", rec.Code)
	}
	var env struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	for _, b := range env.Result {
		if b.ID != "agy" && b.ID != "codex" {
			t.Fatalf("custom tier saw disallowed backend %q", b.ID)
		}
	}

	// Custom tier blocked from claude, allowed for agy and workspace files
	reqClaude := httptest.NewRequest(http.MethodPost, "/rpc/GetAgentCatalog", bytes.NewReader([]byte(`["claude"]`)))
	reqClaude.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqClaude)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("custom GetAgentCatalog(claude) = %d, want 403", rec.Code)
	}

	reqAgy := httptest.NewRequest(http.MethodPost, "/rpc/GetAgentCatalog", bytes.NewReader([]byte(`["agy"]`)))
	reqAgy.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAgy)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom GetAgentCatalog(agy) = %d, want 200", rec.Code)
	}

	reqFiles := httptest.NewRequest(http.MethodPost, "/rpc/ListWorkspaceFiles", bytes.NewReader([]byte("[]")))
	reqFiles.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqFiles)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom ListWorkspaceFiles = %d, want 200", rec.Code)
	}

	// 2. Developer Access Token: gets data_custom (without custom token) + claude allowed
	reqDevCap := httptest.NewRequest(http.MethodGet, "/api/web/capabilities", nil)
	reqDevCap.Header.Set("X-AccordBible-Agent-Token", "dev-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqDevCap)
	var devCap map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &devCap)
	if devCap["custom_authorized"] != true || devCap["agent_authorized"] != true {
		t.Fatalf("dev capabilities = %+v, want both true", devCap)
	}

	reqDevClaude := httptest.NewRequest(http.MethodPost, "/rpc/GetAgentCatalog", bytes.NewReader([]byte(`["claude"]`)))
	reqDevClaude.Header.Set("X-AccordBible-Agent-Token", "dev-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqDevClaude)
	if rec.Code != http.StatusOK {
		t.Fatalf("dev GetAgentCatalog(claude) = %d, want 200", rec.Code)
	}

	// 3. Local Open Mode (both tokens empty): full access with no headers
	openCfg := cfg
	openCfg.CustomToken = ""
	openCfg.AgentToken = ""
	openH := NewWebServer(openCfg, app).Handler()

	rec = httptest.NewRecorder()
	openH.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/web/capabilities", nil))
	var openCap map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &openCap)
	if openCap["local_open_mode"] != true || openCap["custom_authorized"] != true || openCap["agent_authorized"] != true {
		t.Fatalf("local open capabilities = %+v", openCap)
	}

	rec = httptest.NewRecorder()
	openH.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/rpc/GetAgentCatalog", bytes.NewReader([]byte(`["claude"]`))))
	if rec.Code != http.StatusOK {
		t.Fatalf("local open GetAgentCatalog(claude) = %d, want 200", rec.Code)
	}
}

func TestWebServerIsolatesDeveloperAndCustomWorkspaces(t *testing.T) {
	baseDir := t.TempDir()
	devStudies := filepath.Join(baseDir, "agentic-workspace", "studies")
	customStudies := filepath.Join(baseDir, "agentic-workspace-custom", "studies")
	if err := os.MkdirAll(devStudies, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(customStudies, 0o755); err != nil {
		t.Fatal(err)
	}
	devFile := filepath.Join(devStudies, "dev_private.md")
	customFile := filepath.Join(customStudies, "custom_public.md")
	if err := os.WriteFile(devFile, []byte("# Developer Secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(customFile, []byte("# Custom Study"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlink inside custom workspace pointing to developer's private file must be blocked.
	_ = os.Symlink(devFile, filepath.Join(customStudies, "escape.md"))

	app := NewAppWithBaseDir(baseDir)
	app.startup(context.Background())
	defer app.shutdown(context.Background())

	cfg := defaultWebConfig()
	cfg.CustomToken = "cust-tok"
	cfg.AgentToken = "dev-tok"
	cfg.CustomAccessAgents = []string{"agy", "codex"}
	cfg.DeveloperAccessAgents = []string{"agy", "codex", "grok", "claude"}
	h := NewWebServer(cfg, app).Handler()

	// 1. Custom token sees ONLY custom_public.md
	reqCustList := httptest.NewRequest(http.MethodPost, "/rpc/ListWorkspaceFiles", bytes.NewReader([]byte("[]")))
	reqCustList.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqCustList)
	if rec.Code != http.StatusOK {
		t.Fatalf("custom ListWorkspaceFiles status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "custom_public.md") {
		t.Fatalf("custom ListWorkspaceFiles missing custom_public.md: %s", body)
	}
	if strings.Contains(body, "dev_private.md") {
		t.Fatalf("custom ListWorkspaceFiles leaked developer file: %s", body)
	}

	// 2. Custom token CANNOT read developer file via relative, traversal, absolute, or symlink
	for _, attempt := range []string{
		`["studies/dev_private.md"]`,
		`["../agentic-workspace/studies/dev_private.md"]`,
		`["studies/escape.md"]`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/rpc/ReadWorkspaceFile", bytes.NewReader([]byte(attempt)))
		req.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if strings.Contains(rec.Body.String(), "Developer Secret") {
			t.Fatalf("custom ReadWorkspaceFile(%s) leaked developer content: %s", attempt, rec.Body.String())
		}
	}
	absPayload, _ := json.Marshal([]string{devFile})
	reqAbs := httptest.NewRequest(http.MethodPost, "/rpc/ReadAgentFileLink", bytes.NewReader(absPayload))
	reqAbs.Header.Set("X-AccordBible-Custom-Token", "cust-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAbs)
	if strings.Contains(rec.Body.String(), "Developer Secret") {
		t.Fatalf("custom ReadAgentFileLink(abs) leaked developer content: %s", rec.Body.String())
	}

	// 3. Developer token sees dev_private.md and NOT custom_public.md
	reqDevList := httptest.NewRequest(http.MethodPost, "/rpc/ListWorkspaceFiles", bytes.NewReader([]byte("[]")))
	reqDevList.Header.Set("X-AccordBible-Agent-Token", "dev-tok")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqDevList)
	if rec.Code != http.StatusOK {
		t.Fatalf("dev ListWorkspaceFiles status = %d", rec.Code)
	}
	devBody := rec.Body.String()
	if !strings.Contains(devBody, "dev_private.md") {
		t.Fatalf("dev ListWorkspaceFiles missing dev_private.md: %s", devBody)
	}
	if strings.Contains(devBody, "custom_public.md") {
		t.Fatalf("dev ListWorkspaceFiles mixed custom file: %s", devBody)
	}

	// 4. ResolveScriptureLink works with NO server token (for BYO remote agent clients)
	reqRef := httptest.NewRequest(http.MethodPost, "/rpc/ResolveScriptureLink", bytes.NewReader([]byte(`["", "John 3:16"]`)))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqRef)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kind":"bible"`) {
		t.Fatalf("ResolveScriptureLink = %d %s", rec.Code, rec.Body.String())
	}
}
