# AccordBible Web

**A fast, stateless, multi-tenant, responsive Bible study web application powered by Go and Vue 3 + Quasar.**

Built on the same pure-Go SQLite engine and responsive Vue 3 + Quasar interface as **AccordBible Desktop** and **AccordBible Mobile**, compiled into a **single Go binary** with embedded frontend assets (`//go:embed all:frontend/dist`).

---

## Download Latest Release (`v2026.12.24`)

Pre-built standalone binaries are published on [GitHub Releases (Latest — `v2026.12.24`)](https://github.com/accordbible/web/releases/latest) ([release notes](https://github.com/accordbible/web/releases/tag/v2026.12.24)). Every link below always points to the latest release:

**What's new in `v2026.12.24`:**
- Full cross-platform Google Drive notes sync parity with Desktop & Mobile (canonical `.json` Drive format, 3-way SHA-256 hash diff with bidirectional deletes & `conflicts/` copies, automatic sync on load/save/interval/focus, and client-side `.zip` export/import).
- 3-tier Web TTS routing (`localhost` → `wav`/`native`/`web`; LAN `192.x.x.x` → `wav`/`web`; public hosts → Browser Web Speech API only).
- Remote Agent client & AI workspace improvements, refined Web Share controls, and comprehensive user & developer documentation in `docs/english/`.

| Platform | Architecture | Direct Download (Always Latest) |
| :--- | :--- | :--- |
| **Linux** | x86_64 (`amd64`) | [accordbible-web-linux-amd64](https://github.com/accordbible/web/releases/latest/download/accordbible-web-linux-amd64) |
| **Linux** | ARM64 (`arm64`) | [accordbible-web-linux-arm64](https://github.com/accordbible/web/releases/latest/download/accordbible-web-linux-arm64) |
| **macOS** | Universal (Apple Silicon + Intel) | [accordbible-web-darwin-universal](https://github.com/accordbible/web/releases/latest/download/accordbible-web-darwin-universal) |
| **macOS** | Apple Silicon (`arm64`) | [accordbible-web-darwin-arm64](https://github.com/accordbible/web/releases/latest/download/accordbible-web-darwin-arm64) |
| **macOS** | Intel (`amd64`) | [accordbible-web-darwin-amd64](https://github.com/accordbible/web/releases/latest/download/accordbible-web-darwin-amd64) |
| **Windows** | x86_64 (`amd64`) | [accordbible-web-windows-amd64.exe](https://github.com/accordbible/web/releases/latest/download/accordbible-web-windows-amd64.exe) |
| **Windows** | ARM64 (`arm64`) | [accordbible-web-windows-arm64.exe](https://github.com/accordbible/web/releases/latest/download/accordbible-web-windows-arm64.exe) |

Quick install on a Linux x86_64 server:

```bash
curl -fL https://github.com/accordbible/web/releases/latest/download/accordbible-web-linux-amd64 -o accordbible-web
chmod +x accordbible-web
./accordbible-web
```

---

## Privacy & Your Data (Zero Server-Side User Storage)

AccordBible Web is designed so the server **never stores your personal study data**:

- **No user accounts or server database:** You do not register on the server, and the server keeps no database of users, preferences, bookmarks, highlights, or notes.
- **Preferences, tabs, bookmarks, highlights & history:** Stored **100% locally in your browser's `localStorage`** (`accordbible_web_settings_v1`, `accordbible_web_custom_token`, `accordbible_web_agent_token`). Clearing browser data or exporting/importing preferences stays entirely under your control.
- **Personal study notes:** Stored **100% locally in your browser's `IndexedDB`** (`accordbible_notes_v1`), never written to the server's disk.
- **Optional Google Drive Sync (your own account):** If you connect Google Drive, your OAuth token is encrypted with AES-256-GCM inside an `HttpOnly` cookie in *your* browser (never saved in a server database) and used solely to sync your `IndexedDB` notes directly with **your own Google Drive `appDataFolder`**.
- **Exports (`.txt`, `.docx`, `.xlsx`, `.png`):** Generated into a random-token temporary file for immediate browser download and automatically deleted from server temp storage after 15 minutes.

---

## Key Features

- **Startup Full Data Sync:** Before starting the HTTP listener, the server automatically downloads any missing or updated public libraries from `accordbible/data` (plus `accordbible/data_custom` when `developer_data_token` is configured, and audio/podcasts when `sync_audio` is enabled). No client-side selective downloads.
- **Responsive Desktop & Mobile UI + PWA:** Full two-pane resizable split / Multi-Tool workspace on wide screens, 5-tab mobile navigation + Focus Mode + bottom-sheet tooltips on phones, shareable URLs (`/?bb=43&bc=3&bv=16&bbt=NET&tool=commentary`), and PWA support ("Add to Home Screen").
- **Token-Gated Access:**
  - **`custom_access_token`**: Grants per-request access to `data_custom` resources (entered in browser Settings as **Custom Access Token** or `?custom_token=...`).
  - **`developer_access_token` (Developers Only)**: Gates the server-hosted **AccordBible Agents** panel (`agy`, `claude`, `grok`, `codex` + workspace tools) inside `~/accordbible/agentic-workspace/`. Public visitors without a server token cannot execute server-hosted agent commands, **but** they can still connect directly from their browser to their own self-hosted **[AccordBible Agents](https://github.com/accordbible/agents)** (`33378`) or **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** (`9420`) in Settings → *Bring Your Own Agents* with zero traffic passing through the web server.
- **Performance & REST API:** Read-only `immutable=1` SQLite connection pool, HTTP Range audio streaming (`AHB`, `AGNT`, `ARLXX`, `ARLXX-a`, etc.), Gzip compression, per-IP rate limiting, `/health`, and `/api` / `/api/data` REST endpoints.

---

## Developer Architecture: Stateless Multi-Tenancy

Because many independent visitors share one Go server concurrently, AccordBible Web isolates every request with zero mutable shared user state (see [docs/english/development/web_architecture.md](docs/english/development/web_architecture.md) for full details):

1. **Per-request `ForWebRequest(userSettings, customAuthorized)` (`web_server.go`, `internal/config/config.go`):**
   - On every `/rpc/<Method>` POST, the browser attaches a compact base64-encoded JSON header (`X-AccordBible-Settings`) containing only backend-relevant rendering/query settings (`ui_language`, `hebrew_lexicon`, `greek_lexicon`, `opb_*`, `odb_*`, `arlxx_*`, `verses_limit`, `lxx_pair_min_conf`) plus optional `X-AccordBible-Custom-Token`.
   - `web_server.go` creates a lightweight, ephemeral `config.Manager` clone via `ForWebRequest(...)` sharing the read-only resource maps, executes the RPC, and discards the clone when the request finishes. `baseApp` settings are never mutated and nothing is written to server disk.
2. **Server-mutation & Developer Agent Gating (`web_server.go`):**
   - `SaveSettings` / `ResetSettings` are handled purely in browser `localStorage` (`frontend/src/bridge/wails.ts`).
   - Library/module/audio install & delete RPCs return `403` on public web because the server manages data on startup.
   - **AccordBible Agents** & workspace RPCs (`GetAgentBackends`, `StreamWorkspacePrompt`, `ListWorkspaceFiles`, etc.) and the `/events` WebSocket require either a valid `X-AccordBible-Agent-Token` (developer workspace `~/accordbible/agentic-workspace/`) or a valid `X-AccordBible-Custom-Token` (isolated custom workspace `~/accordbible/agentic-workspace-custom/`, restricted to `custom_access_agents`) via constant-time comparison.
3. **Browser Notes & Encrypted Google Drive Cookie (`frontend/src/bridge/notesIdb.ts`, `web_session.go`):**
   - All note RPCs (`GetVerseNote`, `SaveVerseNote`, `GetNotepad`, `ListTopicNotes`, etc.) are intercepted in the browser and stored in `IndexedDB`.
   - `/auth/google/login` → `/auth/google/callback` seals the user's Google OAuth token into an AES-256-GCM encrypted `HttpOnly; SameSite=Lax` cookie keyed by `session_secret`. `/api/notes/drive/sync` performs stateless two-way sync between the browser's `IndexedDB` notes and that user's Google Drive `appDataFolder`.

---

## How to Build & Test Locally

### 1. Build Frontend & Go Binary

```bash
# Single host binary (matches the OS/arch of the machine you build on)
cd frontend && npm install && npm run build && cd ..
go build -trimpath -ldflags="-w -s" -o accordbible-web .

# Or cross-compile all platforms into dist/ (can be run from any directory)
./scripts/build_all.sh

# Skip rebuilding Vue frontend if only Go code changed
./scripts/build_all.sh --skip-frontend
```

`scripts/build_all.sh` produces self-contained, statically linked binaries in `dist/` (with the Vue 3 frontend embedded inside each binary):
- `dist/accordbible-web-linux-amd64` (Linux x86_64 servers)
- `dist/accordbible-web-linux-arm64` (Linux ARM64 servers / Graviton / Raspberry Pi)
- `dist/accordbible-web-windows-amd64.exe` & `dist/accordbible-web-windows-arm64.exe`
- `dist/accordbible-web-darwin-arm64`, `dist/accordbible-web-darwin-amd64`, and `dist/accordbible-web-darwin-universal`

### Deploying & Updating on a Linux Server

Each built binary is **100% standalone** — you can place and run it anywhere on the server (e.g. `/usr/local/bin/accordbible-web`, `/opt/accordbible/accordbible-web`, or `~/accordbible-web`) with **no repository files, Go, Node.js, or `frontend/` directory needed**. It embeds the Vue frontend inside the binary and resolves config/data from `~/accordbible/accordbibleweb.json` (or `--config`) and `~/accordbible` (or `--data-dir`).

1. **Rebuild locally** after pulling or editing code:
   ```bash
   ./scripts/build_all.sh
   ```
2. **Copy and replace** the binary on your Linux server (pick `linux-amd64` or `linux-arm64` to match `uname -m`):
   ```bash
   scp dist/accordbible-web-linux-amd64 user@your-server:/path/to/accordbible-web.new
   ssh user@your-server "chmod +x /path/to/accordbible-web.new && mv /path/to/accordbible-web.new /path/to/accordbible-web"
   ```
   *(Moving `.new` into place atomically avoids "Text file busy" while the old server is still running.)*
3. **Restart the service** (e.g. `sudo systemctl restart accordbible-web`).
   - Replacing this single binary updates **both** the Go backend and the embedded Vue UI.
   - Your existing `~/accordbible/accordbibleweb.json` and downloaded libraries/audio are preserved, and the server will automatically sync any newly updated data on startup.

### 2. Run Locally (Default Port `33377`)

```bash
# Sync all data & audio only (with preferred accents & module allowlist), then exit
./accordbible-web --setup-only --audio-english-accent british --audio-chinese-accent cantonese --audio-modules AHB,AGNT,AHGB,ARLXX,ARLXX-a,NET,CUV,CUVs,Podcast

# Sync databases only (skip audio), then exit
./accordbible-web --setup-only --skip-audio-sync

# Full startup sync (downloads missing/updated data from accordbible/data) + launch
./accordbible-web

# Fast local test using existing ~/accordbible data (skipping startup sync)
./accordbible-web --skip-sync

# Custom port or data directory
./accordbible-web --port 33377 --data-dir ~/accordbible --skip-sync
```

Then open **http://localhost:33377** in your browser (test both desktop width and Chrome/Safari DevTools mobile device mode).

### Command-Line Options (`accordbible-web`)

Precedence order: **CLI flags > environment variables > `accordbibleweb.json` > built-in defaults**.

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--config <path>` | `~/accordbible/accordbibleweb.json` | Path to the server JSON config file |
| `--host <addr>` | `0.0.0.0` | Bind host/interface override |
| `--port <num>` | `33377` | HTTP listen port override |
| `--data-dir <path>` | `~/accordbible` | AccordBible data root directory override |
| `--skip-sync` | `false` | Skip all startup data, audio, and podcast sync (for fast local restarts) |
| `--skip-audio-sync` | `false` | Sync Bible/study databases on startup, but skip audio & podcast sync |
| `--setup-only` | `false` | Run data sync (and audio sync unless `--skip-audio-sync`) and exit without launching the HTTP server |
| `--audio-english-accent <val>` | `american` | Preferred English audio accent when a module has both (`american` or `british`) |
| `--audio-chinese-accent <val>` | `mandarin` | Preferred Chinese audio accent when a module has both (`mandarin` or `cantonese`) |
| `--audio-modules <csv>` | *(all)* | Comma-separated allowlist of audio modules to sync (e.g. `AHB,AGNT,NET,Podcast`) |
| `-h`, `--help` | — | Print CLI usage and exit |

### 3. Run Automated Tests

```bash
go test -run TestWebServerTokenGatingAndIsolation . -count=1
go test ./internal/install/... ./internal/deeplink/... ./internal/i18n/... -count=1
cd frontend && npm run build
```

---

## Server Configuration (`~/accordbible/accordbibleweb.json` or Environment Variables)

On first run, `~/accordbible/accordbibleweb.json` is created automatically with a random `session_secret`. You can also copy [sample_accordbibleweb.json](sample_accordbibleweb.json) to `~/accordbible/accordbibleweb.json` as a starter template. Every setting can also be overridden via environment variables or CLI flags:

| JSON Key | Environment Variable | Default | Description |
| :--- | :--- | :--- | :--- |
| `host` | `ACCORDBIBLE_HOST` | `0.0.0.0` | Bind address |
| `port` | `ACCORDBIBLE_PORT` / `PORT` | `33377` | HTTP port |
| `data_root` | `ACCORDBIBLE_HOME` / `ACCORDBIBLE_DATA_DIR` | `~/accordbible` | Server data directory |
| `public_url` | `ACCORDBIBLE_PUBLIC_URL` | *(auto)* | Public base URL (for OAuth callbacks behind reverse proxy) |
| `custom_access_token` | `ACCORDBIBLE_CUSTOM_ACCESS_TOKEN` | `""` | Passphrase unlocking `data_custom` + agents in `custom_access_agents` |
| `custom_access_agents` | `ACCORDBIBLE_CUSTOM_ACCESS_AGENTS` | `["agy","codex"]` | Agents allowed for `custom_access_token` holders |
| `developer_access_token` | `ACCORDBIBLE_DEVELOPER_ACCESS_TOKEN` | `""` | Developer passphrase unlocking `data_custom` + agents in `developer_access_agents` |
| `developer_access_agents` | `ACCORDBIBLE_DEVELOPER_ACCESS_AGENTS` | `["agy","codex","grok","claude"]` | Agents allowed for `developer_access_token` holders |
| `developer_data_token` | `ACCORDBIBLE_DEVELOPER_DATA_TOKEN` | `""` | GitHub PAT for syncing `accordbible/data_custom` on startup |
| `session_secret` | `ACCORDBIBLE_SESSION_SECRET` | *(auto)* | Secret key for AES-256-GCM encrypted Google OAuth cookies |
| `google_client_id` | `GOOGLE_CLIENT_ID` | `""` | Google OAuth Client ID for per-user Drive notes sync |
| `google_client_secret` | `GOOGLE_CLIENT_SECRET` | `""` | Google OAuth Client Secret |
| `google_redirect_uri` | `GOOGLE_REDIRECT_URI` | `<public_url>/auth/google/callback` | Google OAuth callback URI |
| `sync_audio` | `ACCORDBIBLE_SYNC_AUDIO` | `true` | Sync audio & podcasts on startup |
| `audio_english_accent` | `ACCORDBIBLE_AUDIO_ENGLISH_ACCENT` | `american` | Preferred English audio accent (`american` or `british`) |
| `audio_chinese_accent` | `ACCORDBIBLE_AUDIO_CHINESE_ACCENT` | `mandarin` | Preferred Chinese audio accent (`mandarin` or `cantonese`) |
| `audio_modules` | `ACCORDBIBLE_AUDIO_MODULES` | `[]` *(all)* | Optional allowlist of audio modules to sync (empty syncs all; original-language modules always use normal/`fast` speed while visitors adjust playback speed `0.5×–2×` client-side) |
| `sync_on_start` | `ACCORDBIBLE_SKIP_SYNC` | `true` | Sync libraries on startup (`ACCORDBIBLE_SKIP_SYNC=1` disables) |

### How the Access Levels & Tokens Work Together

When **both** `custom_access_token` and `developer_access_token` are empty `""` (e.g. running locally on your own machine), the server enters **Local Open Mode** and grants full access to `data_custom`, workspace files, and all available agents.

When at least one access token is configured on the server, access is enforced per request as follows:

| Server Config / Visitor State | `data_custom` | Allowed Server Agents | Workspace Files |
| :--- | :--- | :--- | :--- |
| **Both `custom_access_token` & `developer_access_token` are empty** *(Local Open Mode)* | Allowed | All available agents | Allowed |
| **Public visitor** *(tokens set on server, visitor has none)* | No | None *(can still use **Bring Your Own Agents** directly from their browser)* | No |
| **Valid `custom_access_token`** *(Settings → Custom Access Token)* | Allowed | Only backends listed in `custom_access_agents` (e.g. `["agy", "codex"]`); if empty `[]`, no server agents | Isolated `~/accordbible/agentic-workspace-custom/` when `custom_access_agents` is non-empty |
| **Valid `developer_access_token`** *(Settings → Developer Access Token)* | Allowed *(no need to also enter Custom Access Token)* | Backends listed in `developer_access_agents` (e.g. `["agy", "codex", "grok", "claude"]`); if empty `[]`, all available agents | Private `~/accordbible/agentic-workspace/` |

**Server-side enforcement details:**
- `GetAgentBackends` and `GetWorkspaceBackends` filter the returned list to only the backends allowed for the caller's tier.
- Backend-targeted RPCs (`StreamWorkspacePrompt`, `GetAgentCatalog`, `ClearAgentSession`) reject disallowed backends with HTTP `403`.
- **Workspace Isolation:** Custom access token users and developer access token users operate in completely separate directories (`~/accordbible/agentic-workspace-custom/` vs `~/accordbible/agentic-workspace/`), with isolated CLI sessions, process-group cancellation, and scoped `/events` streams while sharing read-only `~/accordbible/data/`.
- `/events` WebSocket accepts valid `developer_access_token`, valid `custom_access_token` (when `custom_access_agents` is non-empty), or no token in Local Open Mode.
- **`developer_data_token`** is separate from visitor tokens: it is a read-only GitHub Personal Access Token used only by the **server → GitHub** during startup / `--setup-only` sync to pull the private `accordbible/data_custom` repo (and custom audio) into `~/accordbible/data_custom`. Leave `""` if not needed.
- **Bring Your Own Agents:** Even without any server access token, any visitor can enter their own **Remote Agent Server URL** (or paste a `agentapp://connect?...` **Pairing URI** and select a **Remote Workspace**) in Settings → *Bring Your Own Agents* to connect directly from their browser to [AccordBible Agents](https://github.com/accordbible/agents) (`:33378`) or [Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app) (`:9420`) over the unified REST + WebSocket API with zero traffic proxied through the web server.

### Google Drive Cloud Notes Sync Setup

- Configure `google_client_id`, `google_client_secret`, and `google_redirect_uri` on the server (visitors never enter OAuth client credentials).
- In **Google Cloud Console → Google Auth Platform → Clients → OAuth client ID (Web application) → Authorized redirect URIs**, register the exact `google_redirect_uri` (both `/auth/google/callback` and `/auth` are handled by the server, e.g. `https://your-domain/auth/google/callback` or `http://localhost:33377/auth/google/callback`).
- Verify what your server sends via `GET /auth/google/status` (returns `configured`, `connected`, and the exact `redirect_uri`).
- Visitors click **Connect Google Drive** in Settings or the Notes panel to sync their browser `IndexedDB` notes directly with their own Google Drive `appDataFolder` via an AES-256-GCM encrypted `HttpOnly` cookie.
- For full step-by-step setup (new credentials, exact Google Cloud Console links, reverse-proxy config) and troubleshooting blocked auth URLs or existing keys (`redirect_uri_mismatch`, `access_denied`, `invalid_client`, `Invalid OAuth state`, 7-day Testing expiry), see [docs/english/integrations/google_drive_notes_sync.md](docs/english/integrations/google_drive_notes_sync.md).

### Docker

```bash
docker compose up --build -d
```

## License

<a href="https://github.com/accordbible/web">AccordBible Web App</a> © 2026 by <a href="https://github.com/accordbible">Eliran Wong</a> is licensed under <a href="https://creativecommons.org/licenses/by-nc-sa/4.0/">Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International</a><img src="https://mirrors.creativecommons.org/presskit/icons/cc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/by.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/nc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/sa.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;">