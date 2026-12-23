# Project Structure

```text
/Users/admin/dev/web/
├── main.go                       # CLI flags, config load, startup sync, HTTP server & graceful shutdown
├── app.go                        # Core App struct and exported RPC methods (Bible, study, audio, exports, AI)
├── web_config.go                 # accordbibleweb.json + env var loader, defaults, constant-time token checks
├── web_server.go                 # HTTP router, reflection /rpc/* dispatcher, /events WS, rate limiter, SPA, media
├── web_runtime.go                # In-memory eventBus, temp export dir (15m TTL), media URL rewriting
├── web_session.go                # AES-256-GCM encrypted Google OAuth cookies & stateless Drive appDataFolder sync
├── workspace_files.go            # Sandboxed agent workspace file tree, editor CRUD, export & link resolver
├── remote_agent.go               # Direct AI personas and Remote Agent Server RPC/WebSocket client helpers
├── journey_map.go                # Biblical journey map rendering helpers
├── map_tiles.go                  # /maptile/ HTTP tile proxy/serving handler
├── playlist.go                   # Audio/podcast playlist helpers
├── sample_accordbibleweb.json    # Annotated template for accordbibleweb.json
├── Dockerfile                    # 3-stage build: Node 22 -> Go 1.26 (CGO_ENABLED=0) -> Alpine 3.21
├── docker-compose.yml            # Container deployment with persistent volume & env vars
├── scripts/
│   └── build_all.sh              # Cross-platform build script (linux/windows/darwin + universal lipo)
├── internal/
│   ├── ai/                       # CLI agent launcher (agy/claude/grok/codex), agy_live.go, direct SSE client, retriever.go
│   │   └── mcp_tools/            # Embedded mcp_data.json (116 tools, 50 elements) & prompt templates
│   ├── api/                      # Triple-colon query engine (query_engine.go)
│   ├── config/                   # UserSettings, resource scanners, highlight palettes, ForWebRequest() isolation
│   ├── db/                       # Pure-Go SQLite pool (modernc.org/sqlite), REGEXP UDF, Bible/study/search/LXX queries
│   ├── deeplink/                 # accordbible://, biblemate://, and web query string parser
│   ├── export/                   # Pure-Go TXT, DOCX (OOXML ZIP), and XLSX (excelize/v2) exporters
│   ├── i18n/                     # Embedded UI translations (eng, tc, sc)
│   ├── install/                  # GitHub sync, manifest SHA tracking, private data_custom & audio catalogs
│   ├── mapimg/                   # Static map image rendering
│   ├── notes/                    # Markdown notes & desktop Google Drive sync helpers
│   ├── parser/                   # Verse reference parser, Bible books data, HTML/Markdown formatters, word diff
│   ├── staticdata/               # Embedded chronology, names, and static reference JSON
│   └── tts/                      # Text-to-speech playback/download helpers
├── frontend/
│   ├── package.json              # Vue 3, Quasar, Pinia, TypeScript, Vite scripts
│   ├── vite.config.ts            # Vite bundler config outputting to frontend/dist (embedded in Go binary)
│   └── src/
│       ├── bridge/
│       │   ├── wails.ts          # Multi-tenant web RPC/WS/settings/BYO-Agent bridge
│       │   └── notesIdb.ts       # Browser IndexedDB notes + Google Drive sync client
│       ├── components/
│       │   └── ai/AiChatView.vue # AccordBible Agents UI (backends, persona/skill, file tree, history, streaming)
│       ├── composables/          # Reusable Vue composition utilities
│       ├── stores/               # Pinia state stores
│       └── utils/                # Client-side helper utilities
├── dist/                         # Output directory for scripts/build_all.sh release binaries
└── docs/
    ├── english/                  # English user, integration, agent, and developer documentation
    ├── simplified_chinese/       # Simplified Chinese docs
    └── traditional_chinese/      # Traditional Chinese docs
```

---

## Where to Start Reading the Code

- **Server startup & config**: [main.go](../../../main.go) → [web_config.go](../../../web_config.go)
- **HTTP routing, token gating & RPC**: [web_server.go](../../../web_server.go) → [web_runtime.go](../../../web_runtime.go)
- **Google Drive OAuth & browser notes sync**: [web_session.go](../../../web_session.go)
- **Browser-side bridge**: [wails.ts](../../../frontend/src/bridge/wails.ts)
- **AccordBible Agents backend**: [agents.go](../../../internal/ai/agents.go), [client.go](../../../internal/ai/client.go), [agy_live.go](../../../internal/ai/agy_live.go), [retriever.go](../../../internal/ai/retriever.go), [workspace_files.go](../../../workspace_files.go)
- **Database & query engine**: [pool.go](../../../internal/db/pool.go), [query_engine.go](../../../internal/api/query_engine.go)
