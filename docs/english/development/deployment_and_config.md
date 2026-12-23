# Deployment & Configuration Reference (`accordbibleweb.json`)

**AccordBible Web** runs as a single static Go binary, via **Docker / Docker Compose**, or behind a reverse proxy (Caddy, Nginx, Cloudflare Tunnel). All server-side configuration and secrets live in `~/accordbible/accordbibleweb.json` (template: [sample_accordbibleweb.json](../../../sample_accordbibleweb.json)) and/or environment variables.

---

## 1. Config File Resolution & Precedence

From `web_config.go` and `main.go`, configuration is loaded in this order (later values override earlier ones):

1. Built-in defaults (`defaultWebConfig()`)
2. JSON config file, located by:
   - `--config <path>` CLI flag, else
   - `ACCORDBIBLE_WEB_CONFIG` env var, else
   - `${ACCORDBIBLE_HOME}/accordbibleweb.json`, else
   - `~/accordbible/accordbibleweb.json`
   *(Legacy JSON keys `custom_token` and `agent_token` are also read if the newer keys are empty.)*
3. Environment variables
4. CLI flags (`--host`, `--port`, `--data-dir`, `--skip-sync`, `--skip-audio-sync`, `--audio-english-accent`, `--audio-chinese-accent`, `--audio-modules`)

If the config file does not exist or `session_secret` is shorter than 32 characters, `loadWebConfig()` generates a random 32-byte hex `session_secret` and writes the file with mode `0600`.

---

## 2. Complete Configuration Reference

| JSON Key | Environment Variable(s) | Default | Purpose |
| :--- | :--- | :--- | :--- |
| `host` | `ACCORDBIBLE_HOST` | `"0.0.0.0"` | Bind address for the HTTP server |
| `port` | `ACCORDBIBLE_PORT`, `PORT` | `33377` | Listening port |
| `data_root` | `ACCORDBIBLE_HOME`, `ACCORDBIBLE_DATA_DIR` | `~/accordbible` | Root directory for `data/`, `data_custom/`, and workspace files |
| `public_url` | `ACCORDBIBLE_PUBLIC_URL` | `""` | Canonical public URL (trailing `/` trimmed), used to derive OAuth callback & `Secure` cookies |
| `custom_access_token` | `ACCORDBIBLE_CUSTOM_ACCESS_TOKEN`, `ACCORDBIBLE_CUSTOM_TOKEN` | `""` | Token unlocking `data_custom` + agents listed in `custom_access_agents` |
| `custom_access_agents` | `ACCORDBIBLE_CUSTOM_ACCESS_AGENTS` (CSV) | `["agy", "codex"]` | Allowed AI CLI backends for `custom_access_token` holders |
| `developer_access_token` | `ACCORDBIBLE_DEVELOPER_ACCESS_TOKEN`, `ACCORDBIBLE_AGENT_TOKEN` | `""` | Developer/admin token unlocking `data_custom` + `developer_access_agents` |
| `developer_access_agents` | `ACCORDBIBLE_DEVELOPER_ACCESS_AGENTS` (CSV) | `["agy", "codex", "grok", "claude"]` | Allowed AI CLI backends for `developer_access_token` holders (`[]` or `["*"]` = all) |
| `developer_data_token` | `ACCORDBIBLE_DEVELOPER_DATA_TOKEN` | `""` | Read-only GitHub PAT (`Contents: Read-only`) for syncing `accordbible/data_custom` |
| `session_secret` | `ACCORDBIBLE_SESSION_SECRET` | auto 64-char hex | Key material (SHA-256) for AES-256-GCM encrypted Google OAuth cookies |
| `google_client_id` | `GOOGLE_CLIENT_ID` | `""` | Google Cloud **Web application** OAuth Client ID |
| `google_client_secret` | `GOOGLE_CLIENT_SECRET` | `""` | Matching OAuth Client Secret |
| `google_redirect_uri` | `GOOGLE_REDIRECT_URI` | `""` | Exact callback URL (e.g. `https://accordbible.example.com/auth/google/callback`) |
| `sync_on_start` | `ACCORDBIBLE_SKIP_SYNC=true\|1` (disables) | `true` | Download/update public data (and `data_custom` if PAT set) on startup |
| `sync_audio` | `ACCORDBIBLE_SYNC_AUDIO` | `true` | Download Bible audio and podcasts during startup sync |
| `audio_english_accent` | `ACCORDBIBLE_AUDIO_ENGLISH_ACCENT` | `"american"` | `"american"` or `"british"` (`uk`, `gb` normalized to `british`) |
| `audio_chinese_accent` | `ACCORDBIBLE_AUDIO_CHINESE_ACCENT` | `"mandarin"` | `"mandarin"` or `"cantonese"` (`yue`, `hk` normalized to `cantonese`) |
| `audio_modules` | `ACCORDBIBLE_AUDIO_MODULES` (CSV) | `[]` | Allowlist of audio modules to sync (e.g. `AHB,AGNT,NET,Podcast`); empty syncs all |
| `rate_limit_per_min` | — | `240` | Per-IP rate limit for `/api`, `/api/data`, and `/rpc/*` |

---

## 3. CLI Flags (`main.go`)

| Flag | Purpose |
| :--- | :--- |
| `--config <path>` | Path to `accordbibleweb.json` |
| `--host <addr>` | Bind host override |
| `--port <num>` | Bind port override |
| `--data-dir <path>` | AccordBible data root override |
| `--skip-sync` | Skip startup library & audio sync (fast local dev restarts) |
| `--skip-audio-sync` | Sync SQLite libraries but skip audio/podcast downloads |
| `--setup-only` | Run startup sync (and audio unless `--skip-audio-sync`), then exit without starting HTTP |
| `--audio-english-accent <val>` | `american` or `british` |
| `--audio-chinese-accent <val>` | `mandarin` or `cantonese` |
| `--audio-modules <csv>` | Comma-separated allowlist of audio modules |

Example: pre-populate a server volume in CI/provisioning without launching HTTP:
```bash
accordbible-web --data-dir /data/accordbible --setup-only --skip-audio-sync
```

---

## 4. Audio Deduplication During Startup Sync

In `main.go`, `selectAudioChoicesForSync()` groups catalog entries by `(custom, module)` so each module folder is downloaded only once:
- Prefers the configured `audio_english_accent` (`american` vs `british`).
- Prefers the configured `audio_chinese_accent` (`mandarin`/`putonghua` vs `cantonese`).
- Always prefers `fast`/`normal` speed on the server; visitors adjust playback speed client-side (`0.5x–2x`).

---

## 5. Deploying with Docker Compose

From `Dockerfile` and `docker-compose.yml`:
- **3-stage build**: `node:22-alpine` builds `frontend/dist` → `golang:1.26-alpine` builds static `CGO_ENABLED=0` binary → `alpine:3.21` minimal runtime with `ca-certificates` and `tzdata`.
- **Health check**: polls `http://127.0.0.1:${ACCORDBIBLE_PORT}/health` every 30s (`start-period=60s`).
- **Volume**: named volume `accordbible_data` mounted at `/data/accordbible`.

```bash
ACCORDBIBLE_PUBLIC_URL="https://accordbible.example.com" \
ACCORDBIBLE_SESSION_SECRET="$(openssl rand -hex 32)" \
ACCORDBIBLE_CUSTOM_TOKEN="your-custom-token" \
ACCORDBIBLE_AGENT_TOKEN="your-developer-token" \
docker compose up -d --build
```

> **Security Tip:** Always set a persistent `ACCORDBIBLE_SESSION_SECRET` in production so visitor Google Drive OAuth cookies survive container restarts.

---

## 6. Reverse Proxy & HTTPS Checklist

1. Terminate **HTTPS** at Caddy, Nginx, or Cloudflare Tunnel and forward HTTP + WebSocket upgrade headers (`Upgrade`, `Connection`) for `/events`.
2. Forward `X-Forwarded-Proto` (so OAuth cookies set `Secure` and redirect URIs use `https://`) and `X-Forwarded-For` (so rate limiting applies per visitor IP rather than the proxy IP).
3. Set `public_url` and `google_redirect_uri` to the exact HTTPS origin:
   - `google_redirect_uri`: `https://<your-domain>/auth/google/callback`
   - Register that exact URL in your Google Cloud **Web application** OAuth client (see [Google Drive Notes Sync](../integrations/google_drive_notes_sync.md)).

---

## 7. Access Modes Summary

- **Local Open Mode** (`custom_access_token` and `developer_access_token` both empty): grants full access to `data_custom` and all installed AI agents without a token. Use **only** on `localhost` or a trusted private LAN.
- **Public Multi-User Mode** (either token configured): public visitors get full Bible study, browser `IndexedDB` notes, optional per-user Google Drive sync, and optional **Bring Your Own Agents** — while `data_custom`, server-hosted agents, workspace files, and `/events` remain gated behind constant-time token checks.
