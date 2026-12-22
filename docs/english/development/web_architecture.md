# AccordBible Web Architecture (Developer Reference)

This document explains how **AccordBible Web** adapts the shared Go + Vue 3 engine from AccordBible Desktop and Mobile into a stateless, multi-tenant web application.

## 1. Request Lifecycle & Per-User Isolation (`ForWebRequest`)

In Desktop and Mobile, there is a single local user, so `App.cfg` holds one mutable `UserSettings` struct on disk. On the Web, many concurrent visitors share the same Go process.

To prevent any cross-user state leakage:

1. **Client-Side Storage (`frontend/src/bridge/wails.ts`):**
   - All user preferences, tabs, bookmarks, highlights, reading history, and tokens are stored in browser `localStorage` (`accordbible_web_settings_v1`, `accordbible_web_custom_token`, `accordbible_web_agent_token`).
   - `SaveSettings` and `ResetSettings` are intercepted in `wails.ts` and never write to server disk.
2. **Per-Request Headers:**
   - Every `/rpc/<Method>` POST includes:
     - `X-AccordBible-Settings`: base64-encoded JSON subset of rendering/query preferences (`ui_language`, `hebrew_lexicon`, `greek_lexicon`, `opb_*`, `odb_*`, `arlxx_*`, `verses_limit`, `lxx_pair_min_conf`).
     - `X-AccordBible-Custom-Token`: optional token for `data_custom` access.
     - `X-AccordBible-Agent-Token`: optional developer token for AccordBible Agents.
3. **Ephemeral Server Clone (`web_server.go` → `internal/config/config.go`):**
   - `s.appForRequest(r)` calls `s.baseApp.cfg.ForWebRequest(userSettings, customOK)`, which returns a shallow clone of `config.Manager` sharing the read-only resource maps (`Bibles`, `Commentaries`, `Lexicons`, etc.) while binding that single request's `Settings` and `customOverride`.
   - Client-supplied secrets (`DeveloperDataToken`, `GoogleClientID`, `GoogleClientSecret`, `GoogleRedirectURI`) are stripped from `X-AccordBible-Settings` before cloning.

## 2. Two-Tier Token Gating & Security Boundaries

Per-request authorization is computed by `WebServer.accessForRequest(r)` in `web_server.go`:

| Server Config / Visitor State | `data_custom` | Allowed Server Agents | Workspace Files |
| :--- | :--- | :--- | :--- |
| **Both `custom_access_token` & `developer_access_token` are empty** *(Local Open Mode)* | Allowed | All available agents (`AllAgents = true`) | Allowed |
| **Public visitor** *(tokens set on server, visitor has none)* | No | None *(can still use **Bring Your Own Agents** browser-direct)* | No |
| **Valid `custom_access_token`** (`X-AccordBible-Custom-Token`, `?custom_token=`, or `?token=`) | Allowed | Only backends in `custom_access_agents` (e.g. `["agy", "codex"]`); if empty `[]`, no server agents | Allowed when `custom_access_agents` is non-empty |
| **Valid `developer_access_token`** (`X-AccordBible-Agent-Token`, `Authorization: Bearer ...`, `?agent_token=`, or `?token=`) | Allowed *(automatically includes `data_custom`)* | Backends in `developer_access_agents` (e.g. `["agy", "codex", "grok", "claude"]`); if empty `[]`, all available agents | Allowed |

- **Constant-time token verification:** Both tokens are checked via `crypto/subtle.ConstantTimeCompare`.
- **Per-backend enforcement:**
  - `GetAgentBackends` and `GetWorkspaceBackends` filter their results to `access.AllowsBackend(id)`.
  - `StreamWorkspacePrompt`, `GetAgentCatalog`, and `ClearAgentSession` check `access.AllowsBackend(requestedBackend)` before execution and return HTTP `403` if disallowed.
  - `/events` WebSocket requires `access.AgentAccess` (allowed in Local Open Mode, with `developer_access_token`, or with `custom_access_token` when `custom_access_agents` is non-empty).
- **Browser-Direct Bring Your Own Agents (`frontend/src/bridge/wails.ts`):**
  - When a user sets `remote_agent_url` (+ optional `remote_agent_token`) in Settings, all 18 agent & workspace RPCs and `/events` connect directly from the browser to their remote server.
  - `parseRequestSettings` strips `RemoteAgentURL` and `RemoteAgentToken` on the server to prevent SSRF.
- **Server-Managed RPCs (`serverManagedMethods`):**
  - `PrepareLibrary`, `InstallDataModule`, `UninstallDataModule`, `InstallBibleAudio`, `DeleteBibleAudio`, `SaveDeveloperDataToken`, `VerifyDeveloperDataToken`, and `ApplyAppUpdate` return HTTP `403` on public web.
- **Read-Only SQLite (`internal/db/pool.go`):**
  - All databases are opened with `?mode=ro&immutable=1&_pragma=query_only(ON)` to eliminate file-locking contention under concurrent web traffic.

## 3. Browser Notes (`IndexedDB`) & Per-User Google Drive Sync

- **Local Browser Store (`frontend/src/bridge/notesIdb.ts`):**
  - Intercepts all note RPCs (`GetVerseNote`, `SaveVerseNote`, `GetChapterNote`, `SaveChapterNote`, `GetBookNote`, `SaveBookNote`, `GetNotepad`, `SaveNotepad`, `ListTopicNotes`, `ReadTopicNote`, `SaveTopicNote`, `CreateTopicNote`, `RenameTopicNote`, `DeleteTopicNote`, `SearchNotes`, `ExportNotesZip`, `ImportNotesArchive`) and stores them in browser `IndexedDB` (`accordbible_notes_v1`).
- **Encrypted OAuth Cookie (`web_session.go`):**
  - `GET /auth/google/login` starts OAuth 2.0 (`drive.appdata` scope) with a CSRF state cookie.
  - `GET /auth/google/callback` exchanges the code and seals `{ access_token, refresh_token, expiry_unix }` using AES-256-GCM (keyed by SHA-256 of `session_secret`) into an `HttpOnly; SameSite=Lax` cookie (`accordbible_gdrive`).
  - `POST /api/notes/drive/sync` receives the browser's `IndexedDB` notes, decrypts that visitor's cookie, performs two-way timestamp-based sync against **their own** Google Drive `appDataFolder`, and returns any newer remote notes to merge back into `IndexedDB`.

## 4. Startup Sync & Deployment

- On startup (`main.go`), `runStartupSync` runs `install.Prepare` with `SelectiveMode: false` (downloading all missing/updated public data from `accordbible/data`, optional `accordbible/data_custom` via server `developer_data_token`, and audio/podcasts when `sync_audio` is enabled), then pre-warms the in-memory morphology index before binding the HTTP listener (default port `33377`).
- Temporary exports (`web_runtime.go`) are written to random-token paths under `os.TempDir()` and automatically deleted after 15 minutes.
