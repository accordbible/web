# Architecture Overview

**AccordBible Web** is a single-binary, pure-Go (`CGO_ENABLED=0`) server that embeds a compiled **Vue 3 + Quasar + TypeScript** SPA (`//go:embed all:frontend/dist`) and serves rich biblical study data from read-only SQLite databases.

```mermaid
flowchart LR
    Browser["Browser (Vue 3 + Quasar SPA)"]
    Bridge["frontend/src/bridge/wails.ts"]
    LS["localStorage (settings/tokens)"]
    IDB["IndexedDB (personal notes)"]
    WS["WebServer (web_server.go)"]
    App["App RPC Methods (app.go)"]
    Cfg["config.Manager (ForWebRequest)"]
    DB["SQLite Pool (internal/db/pool.go)"]
    AI["Agent Runner (internal/ai/*)"]
    GDrive["Google Drive appDataFolder"]
    Remote["User Remote Agent Server"]

    Browser --> Bridge
    Bridge <--> LS
    Bridge <--> IDB
    Bridge -- "POST /rpc/*, GET /api*, media" --> WS
    Bridge -. "WS /events (token / local open)" .-> WS
    Bridge -. "Optional direct BYO-Agent" .-> Remote
    WS --> Cfg
    WS --> App
    WS -- "/auth/google/*, /api/notes/drive/sync" --> GDrive
    App --> DB
    App --> AI
```

---

## 1. Core Architectural Layers

### Frontend (`frontend/`)
- **Framework**: Vue 3 (`<script setup>`), Quasar UI components, Pinia state stores, TypeScript, Vite.
- **RPC Bridge** (`frontend/src/bridge/wails.ts`): provides the exact same `callGo(method, ...args)` and `onGoEvent(name, cb)` interface used in desktop builds, adapted for multi-tenant browsers:
  - Settings stay in browser `localStorage` (`accordbible_web_settings_v1`).
  - Personal notes live in browser `IndexedDB` (`notesIdb.ts`), optionally synced to each user's own Google Drive `appDataFolder`.
  - Per-request rendering/query settings travel in the compact Base64 header `X-AccordBible-Settings`.
  - Optional access tokens (`X-AccordBible-Custom-Token`, `X-AccordBible-Agent-Token`) are attached when configured.
  - Optional **Bring Your Own Agents** URL (`remote_agent_url`) connects directly from the browser to a user-owned Remote Agent Server.

### HTTP & Multi-Tenant Server (`main.go`, `web_server.go`, `web_config.go`, `web_runtime.go`, `web_session.go`)
- **`main.go`**: parses CLI flags (`--config`, `--host`, `--port`, `--data-dir`, `--skip-sync`, `--skip-audio-sync`, `--setup-only`, audio accent/module filters), runs startup data sync via `internal/install`, pre-warms the original-language morphology index (`app.WarmOriginalLookup()`), and serves HTTP with graceful `SIGINT`/`SIGTERM` shutdown.
- **`web_server.go`**: routes `/health`, `/auth/google/*`, `/api/notes/drive/sync`, `/api/web/capabilities`, `/events` (WebSocket), `/api/data`, `/api`, `/rpc/<Method>`, media prefixes (`/audio/`, `/podcast/`, `/bookmedia/`, `/dbimage/`, `/maptile/`, `/timelines/`, `/exports/`, and original-language audio shortcuts), and the embedded SPA with Gzip and `Cache-Control` headers.
- **Reflection RPC Dispatcher**: `handleRPC()` checks `clientHandledMethods`, `serverManagedMethods`, and `agentOnlyMethods`, validates tiered backend allowlists, unmarshals JSON argument arrays into Go parameter types, invokes the matching method on either a per-request cloned `*App` or `baseApp` (for stateful streaming agents), and rewrites temp export paths to `/exports/<token>/<filename>`.
- **`web_runtime.go`**: implements the in-memory `eventBus` (pub/sub for WebSocket events), short-lived temporary export directory (`webExportRoot`, auto-cleaned after 15 minutes), and `rewriteMediaURLs()`.
- **`web_session.go`**: encrypts per-user Google OAuth tokens into `HttpOnly`, `SameSite=Lax` cookies using AES-256-GCM derived from SHA-256(`session_secret`).

### Domain & Data Layer (`app.go`, `internal/*`)
- **`app.go`**: defines the `App` struct and ~160+ exported RPC methods spanning Bible chapters, reverse interlinear, LXX alignment, morphology, search, commentaries, lexicons, collections, dictionaries, encyclopedias, EXLB entities, maps, chronology, reading plans, audio/podcasts, notes, exports, and AI/agents.
- **`internal/config/config.go`**: manages resource discovery (`ScanResources()`), `UserSettings`, highlight palettes, and `ForWebRequest()` isolation.
- **`internal/db/`**: pure-Go SQLite (`modernc.org/sqlite`) connection pool (`pool.go`) opening library databases read-only with `immutable=1`, `query_only(ON)`, and `temp_store(MEMORY)`. Registers a custom `REGEXP` scalar function for regex Bible search.
- **`internal/api/query_engine.go`**: executes triple-colon queries (`keyword:::options:::query`) for both `/api` and `/api/data`.
- **`internal/ai/`**: manages signed-in CLI backends (`agy`, `claude`, `grok`, `codex`), live Antigravity thinking/tool watching (`agy_live.go`), direct HTTP AI streaming (`client.go`), Python retriever slash commands (`retriever.go`), and embedded MCP tools (`mcp_tools/`).
- **`internal/install/`**: handles GitHub-based downloading, manifest SHA tracking (`.installed_manifest.json`), selective/full sync, private `accordbible/data_custom` sync, and audio catalog management.
- **`internal/export/`**: pure-Go generators for `.txt`, `.docx` (OOXML ZIP without pandoc), and `.xlsx` (`excelize/v2`).
- **`internal/deeplink/`**: parses `accordbible://`, `biblemate://`, and web query deep links.

---

## 2. Key Design Decisions

1. **Zero CGO**: using `modernc.org/sqlite` and pure-Go `.docx`/`.xlsx`/image encoders produces static cross-platform binaries with a minimal Alpine Docker runtime.
2. **Stateless Multi-Tenancy**: shared read-only SQLite databases stay pooled across all visitors, while preferences, notes, and tokens remain strictly per-browser or per-request.
3. **Zero Server-Side User Notes**: public web visitors never store notes on the server disk; Google Drive sync proxies only between the browser's IndexedDB and that visitor's own `appDataFolder`.
4. **Fail-Closed Token Gating**: setting either `custom_access_token` or `developer_access_token` locks `data_custom`, server-hosted agents, workspace files, and `/events` behind constant-time verification.
5. **SSRF Protection**: `parseRequestSettings()` explicitly wipes `developer_data_token`, Google credentials, `remote_agent_url`, and `remote_agent_token` from incoming client headers.
