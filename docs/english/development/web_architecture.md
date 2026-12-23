# Multi-Tenant Web Architecture

This document details how **AccordBible Web** isolates concurrent visitors on a single server process without requiring user accounts or server-side databases for user state.

For configuration keys and reverse-proxy deployment steps, see [Deployment & Configuration](deployment_and_config.md).

---

## 1. Per-Request Isolation Flow

Every `/rpc/<Method>` and `/api*` request constructs a lightweight request-scoped view via `WebServer.appForRequest(r)` (`web_server.go`):

1. **Access evaluation (`accessForRequest`)**: checks `IsLocalOpenMode()`, `X-AccordBible-Custom-Token`, and `X-AccordBible-Agent-Token` using `crypto/subtle.ConstantTimeCompare`.
2. **Settings header decoding (`parseRequestSettings`)**: decodes the Base64 JSON header `X-AccordBible-Settings` on top of `config.DefaultUserSettings()`.
   - Only compact rendering/query keys are transmitted by the browser (`ui_language`, `hebrew_lexicon`, `greek_lexicon`, `opb_*`, `odb_*`, `arlxx_*`, `verses_limit`, `lxx_pair_min_conf`).
   - Sensitive fields (`DeveloperDataToken`, `GoogleClientID`, `GoogleClientSecret`, `GoogleRedirectURI`, `RemoteAgentURL`, `RemoteAgentToken`) are forcibly cleared on the server.
3. **Shallow `*App` clone**: copies `*s.baseApp`, assigns `reqCfg := s.baseApp.cfg.ForWebRequest(userSettings, customOK)`, and constructs a fresh `api.NewEngine(reqCfg)`.
   - All scanned resource maps (`Bibles`, `BiblesCustom`, `Commentaries`, etc.) are shared read-only with zero copying.
   - `customOverride` and `Settings` are isolated per request, so concurrent visitors never leak translations, languages, or `data_custom` privileges.

Exception: methods in `agentOnlyMethods` run against `s.baseApp` so active CLI sessions, cancellation handles, and the `eventBus` emitter are shared.

---

## 2. Where Each Kind of State Lives

| Data | Storage Location | Server Sees It? |
| :--- | :--- | :--- |
| User preferences (theme, font size, layout, default Bibles, bookmarks, highlights, reading plan) | Browser `localStorage` (`accordbible_web_settings_v1`) | Only compact query/rendering subset via `X-AccordBible-Settings` header |
| Custom & developer access tokens | Browser `localStorage` (`accordbible_web_custom_token`, `accordbible_web_agent_token`) | Sent per request via header or WS query param |
| Personal notes & notepad | Browser `IndexedDB` (`frontend/src/bridge/notesIdb.ts`) | Never stored on server disk |
| Google Drive OAuth tokens (optional) | Encrypted `HttpOnly` browser cookie (`accordbible_gdrive`, AES-256-GCM) | Decrypted in memory only during `/api/notes/drive/sync` |
| AccordBible library (`data/`, `data_custom/`) | Server filesystem (`data_root`) | Yes (read-only SQLite pool) |
| Temporary exports (`.docx`, `.xlsx`, `.txt`, `.md`, `.png`) | Server temp dir (`webExportRoot`) | Served once via `/exports/<token>/<file>`, auto-deleted after **15 minutes** |

---

## 3. RPC Method Classification (`web_server.go`)

Every `POST /rpc/<Method>` call falls into one of four categories:

1. **Client-handled (`clientHandledMethods`)** — `SaveSettings`, `ResetSettings`: intercepted in `wails.ts` (persisted in `localStorage`) and return `{"result": null}` if called directly on the server.
2. **Server-managed (`serverManagedMethods`)** — return HTTP `403 Forbidden` on web:
   `PrepareLibrary`, `InstallDataModule`, `UninstallDataModule`, `InstallBibleAudio`, `DeleteBibleAudio`, `SaveDeveloperDataToken`, `VerifyDeveloperDataToken`, `ApplyAppUpdate`, `ConnectGoogleDrive`, `DisconnectGoogleDrive`, `SyncNotesNow`.
3. **Agent-gated (`agentOnlyMethods`)** — require valid agent authorization (or Local Open Mode) and respect per-tier backend allowlists:
   `GetWorkspaceBackends`, `GetAgentBackends`, `GetAgentCatalog`, `ClearAgentSession`, `RunAgentLookup`, `StreamWorkspacePrompt`, `CancelAIChat`, `GetMCPTools`, `StreamAIChat`, `ListWorkspaceFiles`, `ReadWorkspaceFile`, `ReadAgentFileLink`, `ResolveAgentLink`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `RevealWorkspaceFile`, `ExportWorkspaceFile`.
4. **Public multi-tenant RPCs** — everything else (Bible reading, search, commentaries, lexicons, maps, chronology, audio/podcasts, exports, deep link parsing, etc.), executed against the isolated request-scoped `*App`.

---

## 4. Capabilities & HTTP Endpoints

| Route | Auth | Purpose |
| :--- | :--- | :--- |
| `GET /health` | None (unthrottled) | Returns `{"status": "ok", "app": "AccordBible Web"}` |
| `GET /api/web/capabilities` | Optional tokens / cookie | Tells the SPA `is_web`, `local_open_mode`, `custom_authorized`, `agent_enabled`, `agent_authorized`, `google_configured`, `google_connected`, `google_redirect_uri` |
| `GET /auth/google/status` | Optional cookie | Google OAuth configuration and connection state |
| `GET /auth/google/login` | None | Starts OAuth 2.0 Authorization Code flow (`drive.appdata` scope, `oauth_state` CSRF cookie) |
| `GET /auth/google/callback` (alias `/auth`) | OAuth state cookie | Exchanges code for tokens, seals into `accordbible_gdrive` cookie |
| `GET/POST /auth/google/logout` | Cookie | Clears `accordbible_gdrive` cookie |
| `POST /api/notes/drive/sync` | `accordbible_gdrive` cookie | Stateless two-way sync between browser IndexedDB notes and Google Drive `appDataFolder` |
| `GET /events` | Agent token / Local Open Mode | WebSocket stream for `workspace:event`, `ai:chunk`, `ai:done`, `export-ready`, etc. |
| `GET /api/data` | Optional custom token | Rate-limited JSON triple-colon query API |
| `GET /api` | Optional custom token | Rate-limited plain-text triple-colon query API |
| `POST /rpc/<Method>` | Per-method rules | Rate-limited JSON RPC endpoint |
| `GET /exports/<tok>/<file>` | Unguessable 12-byte hex token | Serves temporary export as attachment |
| `GET /ahb_audio/`, `/agnt_audio/`, `/arlxx_audio/`, `/arlxx_a_audio/`, `/bhs5_audio/`, `/ognt_audio/`, `/lxx_audio/`, `/lxx_a_audio/`, `/audio/`, `/podcast/`, `/timelines/`, `/bookmedia/`, `/maptile/`, `/dbimage/` | Public (custom paths require `customAuthorized`) | Safe static/BLOB media serving with path-traversal protection and 24-hour cache headers |
| `GET /*` | None | Embedded Vue 3 SPA (`index.html` with `no-cache`; `assets/*` with `max-age=31536000, immutable`; Gzip > 1 KB) |

---

## 5. Rate Limiting & CORS

- `ipRateLimiter` enforces `rate_limit_per_min` (default `240` requests/min) per client IP (reading the first entry of `X-Forwarded-For` when behind a reverse proxy).
- Buckets auto-prune when map size exceeds `4096`.
- `/health`, static media, and SPA asset requests are **unthrottled**; `/api`, `/api/data`, and `/rpc/*` are rate-limited.
- `/rpc/*` echoes `Origin` for CORS preflight (`OPTIONS`) and allows `Content-Type`, `Authorization`, `X-AccordBible-Agent-Token`, `X-AccordBible-Custom-Token`, and `X-AccordBible-Settings`.
