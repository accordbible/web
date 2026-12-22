package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// WebConfig holds server-only configuration stored in ~/accordbible/accordbibleweb.json
// and/or environment variables. None of these fields are exposed to public web clients.
type WebConfig struct {
	Host               string `json:"host"`
	Port               int    `json:"port"`
	DataRoot           string `json:"data_root"`
	PublicURL             string   `json:"public_url"`
	CustomToken           string   `json:"custom_access_token"`
	CustomAccessAgents    []string `json:"custom_access_agents"`
	AgentToken            string   `json:"developer_access_token"`
	DeveloperAccessAgents []string `json:"developer_access_agents"`
	DeveloperDataToken    string   `json:"developer_data_token"`
	SessionSecret      string `json:"session_secret"`
	GoogleClientID     string `json:"google_client_id"`
	GoogleClientSecret string `json:"google_client_secret"`
	GoogleRedirectURI  string `json:"google_redirect_uri"`
	SyncOnStart        bool     `json:"sync_on_start"`
	SyncAudio          bool     `json:"sync_audio"`
	AudioEnglishAccent string   `json:"audio_english_accent"`
	AudioChineseAccent string   `json:"audio_chinese_accent"`
	AudioModules       []string `json:"audio_modules"`
	RateLimitPerMin    int      `json:"rate_limit_per_min"`
}

func defaultWebConfig() WebConfig {
	home, _ := os.UserHomeDir()
	return WebConfig{
		Host:                  "0.0.0.0",
		Port:                  33377,
		DataRoot:              filepath.Join(home, "accordbible"),
		CustomAccessAgents:    []string{"agy", "codex"},
		DeveloperAccessAgents: []string{"agy", "codex", "grok", "claude"},
		SyncOnStart:           true,
		SyncAudio:             true,
		AudioEnglishAccent:    "american",
		AudioChineseAccent:    "mandarin",
		AudioModules:          []string{},
		RateLimitPerMin:       240,
	}
}

func normalizeEnglishAccent(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "british", "uk", "gb":
		return "british"
	default:
		return "american"
	}
}

func normalizeChineseAccent(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "cantonese", "yue", "hk":
		return "cantonese"
	default:
		return "mandarin"
	}
}

func parseCSVList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func loadWebConfig(configPath string) (WebConfig, string, error) {
	cfg := defaultWebConfig()
	if strings.TrimSpace(configPath) == "" {
		configPath = strings.TrimSpace(os.Getenv("ACCORDBIBLE_WEB_CONFIG"))
	}
	if configPath == "" {
		home, _ := os.UserHomeDir()
		root := strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOME"))
		if root == "" {
			root = filepath.Join(home, "accordbible")
		}
		configPath = filepath.Join(root, "accordbibleweb.json")
	}

	if raw, err := os.ReadFile(configPath); err == nil {
		_ = json.Unmarshal(raw, &cfg)
		// Backwards-compatible fallback for older custom_token / agent_token keys.
		var legacy struct {
			CustomToken string `json:"custom_token"`
			AgentToken  string `json:"agent_token"`
		}
		if json.Unmarshal(raw, &legacy) == nil {
			if cfg.CustomToken == "" && legacy.CustomToken != "" {
				cfg.CustomToken = legacy.CustomToken
			}
			if cfg.AgentToken == "" && legacy.AgentToken != "" {
				cfg.AgentToken = legacy.AgentToken
			}
		}
	}

	// Environment variable overrides (Docker / systemd friendly).
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOST")); v != "" {
		cfg.Host = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_PORT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Port = n
		}
	} else if v := strings.TrimSpace(os.Getenv("PORT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Port = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOME")); v != "" {
		cfg.DataRoot = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_DATA_DIR")); v != "" {
		cfg.DataRoot = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_PUBLIC_URL")); v != "" {
		cfg.PublicURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_CUSTOM_ACCESS_TOKEN")); v != "" {
		cfg.CustomToken = v
	} else if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_CUSTOM_TOKEN")); v != "" {
		cfg.CustomToken = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_DEVELOPER_ACCESS_TOKEN")); v != "" {
		cfg.AgentToken = v
	} else if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_AGENT_TOKEN")); v != "" {
		cfg.AgentToken = v
	}
	if v, ok := os.LookupEnv("ACCORDBIBLE_CUSTOM_ACCESS_AGENTS"); ok {
		cfg.CustomAccessAgents = parseCSVList(v)
	}
	if v, ok := os.LookupEnv("ACCORDBIBLE_DEVELOPER_ACCESS_AGENTS"); ok {
		cfg.DeveloperAccessAgents = parseCSVList(v)
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_DEVELOPER_DATA_TOKEN")); v != "" {
		cfg.DeveloperDataToken = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_SESSION_SECRET")); v != "" {
		cfg.SessionSecret = v
	}
	if v := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")); v != "" {
		cfg.GoogleClientID = v
	}
	if v := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")); v != "" {
		cfg.GoogleClientSecret = v
	}
	if v := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URI")); v != "" {
		cfg.GoogleRedirectURI = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_SYNC_AUDIO")); v != "" {
		cfg.SyncAudio = strings.EqualFold(v, "true") || v == "1"
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_AUDIO_ENGLISH_ACCENT")); v != "" {
		cfg.AudioEnglishAccent = v
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_AUDIO_CHINESE_ACCENT")); v != "" {
		cfg.AudioChineseAccent = v
	}
	if v, ok := os.LookupEnv("ACCORDBIBLE_AUDIO_MODULES"); ok && strings.TrimSpace(v) != "" {
		cfg.AudioModules = parseCSVList(v)
	}
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_SKIP_SYNC")); strings.EqualFold(v, "true") || v == "1" {
		cfg.SyncOnStart = false
	}

	cfg.AudioEnglishAccent = normalizeEnglishAccent(cfg.AudioEnglishAccent)
	cfg.AudioChineseAccent = normalizeChineseAccent(cfg.AudioChineseAccent)
	if cfg.AudioModules == nil {
		cfg.AudioModules = []string{}
	}

	if cfg.Port <= 0 {
		cfg.Port = 33377
	}
	if cfg.Host == "" {
		cfg.Host = "0.0.0.0"
	}
	if cfg.DataRoot == "" {
		home, _ := os.UserHomeDir()
		cfg.DataRoot = filepath.Join(home, "accordbible")
	}

	// Ensure a persistent 32-byte hex session secret exists for encrypted Google OAuth cookies.
	needSave := false
	if len(cfg.SessionSecret) < 32 {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		cfg.SessionSecret = hex.EncodeToString(buf)
		needSave = true
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		needSave = true
	}
	if needSave {
		_ = os.MkdirAll(filepath.Dir(configPath), 0o755)
		if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
			_ = os.WriteFile(configPath, append(b, '\n'), 0o600)
		}
	}

	return cfg, configPath, nil
}

func (c WebConfig) IsLocalOpenMode() bool {
	return strings.TrimSpace(c.CustomToken) == "" && strings.TrimSpace(c.AgentToken) == ""
}

func (c WebConfig) CheckCustomToken(candidate string) bool {
	expected := strings.TrimSpace(c.CustomToken)
	candidate = strings.TrimSpace(candidate)
	if expected == "" || candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(candidate)) == 1
}

func (c WebConfig) CheckAgentToken(candidate string) bool {
	expected := strings.TrimSpace(c.AgentToken)
	candidate = strings.TrimSpace(candidate)
	if expected == "" || candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(candidate)) == 1
}

func (c WebConfig) GoogleConfigured() bool {
	return strings.TrimSpace(c.GoogleClientID) != "" && strings.TrimSpace(c.GoogleClientSecret) != ""
}
