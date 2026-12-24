# AccordBible Agents (Server-Hosted & Local Workspace Guide)

**AccordBible Agents** integrates signed-in AI coding/research CLIs directly into AccordBible Web alongside the built-in Scripture workspace, local Python database retrievers, study file explorer, and MCP tool catalog.

This guide covers how the Agents UI (`AiChatView.vue`), the Go agent runner (`internal/ai/*`), workspace file tools (`workspace_files.go`), MCP tools (`internal/ai/mcp_tools/`), and server-side token gating (`web_server.go` / `web_config.go`) work together.

> For running a **standalone** agent backend on your own laptop/workstation and connecting to it from a public AccordBible Web instance (Bring Your Own Agents), see [Remote Agent Server](remote_agent_server.md).

---

## 1. Supported CLI Backends

`internal/ai/agents.go` exposes four signed-in CLI backends in a fixed order:

| ID | Label | Workspace Folder | Output / Streaming Format | Resume Flag |
| :--- | :--- | :--- | :--- | :--- |
| `agy` | Antigravity | `.agents/` | `--output-format stream-json` + live SQLite/transcript watcher (`agy_live.go`) | `--conversation <id>` |
| `claude` | Claude Code | `.claude/` | `--output-format stream-json --include-partial-messages` | `--resume <id>` |
| `grok` | Grok Build | `.grok/` | `--output-format streaming-messages-json --include-partial-messages` | `--resume <id>` |
| `codex` | Codex | `.codex/` | `exec --json` with `-c show_raw_agent_reasoning=true` and `-o <final-file>` | `exec resume ... <id> -` |

### CLI Discovery (`LookupCLI`)
Because server/GUI processes often do not inherit a login shell `PATH`, `LookupCLI()` searches:
1. Current process `PATH` via `exec.LookPath`.
2. `~/.local/bin`
3. `~/.grok/bin`
4. `/opt/homebrew/bin`
5. `/usr/local/bin`
6. The newest Node version under `~/.nvm/versions/node/<version>/bin`

`agentCommandEnv()` prepends those same directories to `PATH` before launching each CLI subprocess.

### How Each CLI Receives Instructions & Prompts
From `PlanWorkspaceLaunch()` and `StreamWorkspaceCLI()`:

- **Claude Code (`claude`)**: receives workspace instructions via `--append-system-prompt`, keeps the user text after `--` (so leading slash commands stay slash commands), and runs with `--permission-mode bypassPermissions --system-prompt-snapshot off`.
- **Grok Build (`grok`)**: receives workspace instructions via `--rules`, reads the user prompt from a temp file via `--prompt-file`, runs with `--cwd <workspace> --always-approve --no-plan`, and sets `GROK_DISABLE_AUTOUPDATER=1`.
- **Codex (`codex`)**: receives the composed prompt (instructions + user text) on `stdin`, runs with `-C <workspace> -s danger-full-access -a never --search -c show_raw_agent_reasoning=true`, and writes its final polished answer to a temp file (`-o <path>`), which replaces the draft stream with a clean `replace_text` event.
- **Antigravity (`agy`)**: receives the composed prompt via `-p <prompt>` with `--dangerously-skip-permissions --disable-slash-commands`. While a turn runs, `watchAgyLive()` polls `~/.gemini/antigravity-cli` and `~/.gemini/antigravity` every 250 ms (both the conversation SQLite DB `steps` table and `transcript_full.jsonl` / `transcript.jsonl`) to stream planner thinking and active tool calls—including spawned subagents—before the transcript flushes.

Session IDs are captured from `session_id`, `sessionId`, `conversation_id`, `conversationId`, `thread_id`, or `step_update.conversation_id` and cached per backend in `ai.Client`. Calling `ClearAgentSession(backend)` resets that backend's session so the next prompt starts a fresh conversation.

---

## 2. Workspace Isolation & Session Scoping

Server-hosted agents run inside two completely separate workspace directories under `data_root` (`~/accordbible/` by default):
- **Developer Access Token / Local Open Mode:** `~/accordbible/agentic-workspace/` (`scope: "developer"`)
- **Custom Access Token:** `~/accordbible/agentic-workspace-custom/` (`scope: "custom"`)

Both workspaces share read-only Bible databases under `~/accordbible/data/` (and `~/accordbible/data_custom/`), while keeping study outputs (`studies/`), notes, images, CLI sessions, process-group cancellation (`CancelScope`), and `/events` WebSocket streams strictly isolated.

---

## 3. Workspace Catalog: Personas, Skills & Slash Commands

`LoadAgentCatalog(workspace, backend)` reads metadata directly from the backend's hidden folder inside the active workspace (`agentic-workspace` or `agentic-workspace-custom`):

- **Personas**: level-2 (`## `) headings parsed from `<folder>/agents.md`. `"Auto"` is always listed first.
- **Skills**: subdirectories inside `<folder>/skills/` (excluding dotfiles). `"Auto"` is always listed first. When a specific skill is chosen, `AgentInstructions()` instructs the agent to read `<folder>/skills/<skill>/SKILL.md` before answering.
- **Slash Commands**: `*.md` filenames (without extension) from `<folder>/commands/` and `<folder>/workflows/`.

### Local Python Retriever Slash Commands (`RunAgentLookup`)
When a user types a direct lookup command starting with `/`, `internal/ai/retriever.go` executes the matching local Python script under `.agents/skills/` **without calling an AI model** (60-second timeout, output capped at 120,000 bytes):

| Command | Script (under `.agents/skills/`) |
| :--- | :--- |
| `/bible` | `bible/bible_retriever.py` |
| `/commentary` | `commentary/commentary_retriever.py` |
| `/xrefs` | `xrefs/xrefs_retriever.py` |
| `/lexicon` | `lexicon/lexicon_retriever.py` |
| `/morphology` | `morphology/morphology_retriever.py` |
| `/interlinear` | `interlinear/interlinear_retriever.py` |
| `/original` | `original/original_retriever.py` |
| `/search` | `search/search_retriever.py` |
| `/summary`, `/chapter-summary` | `chapter-summary/chapter_summary_retriever.py` |
| `/analysis`, `/book-analysis` | `book-analysis/book_analysis_retriever.py` |
| `/testimony` | `testimony/testimony_retriever.py` |

If the command is not one of the direct retrievers above, `AgentLookup.Direct` is `false` and the frontend routes the prompt to the selected CLI backend.

---

## 4. Workspace File Tools & Link Resolution

`workspace_files.go` powers the **Saved studies** drawer in `AiChatView.vue` and resolves clickable links inside agent replies.

### Visible Folders & File Types
`listWorkspaceTree()` scans the active workspace (`~/accordbible/agentic-workspace` for developer access, `~/accordbible/agentic-workspace-custom` for custom access) and orders folders by their most recently modified visible item (with empty folders sorted alphabetically underneath, and items inside each folder newest-first):

| Folder | Visible Extensions | Editable / Deletable / Renamable |
| :--- | :--- | :--- |
| `studies/` | `.md` (sorted newest-first) | Yes (except `README.md`) |
| `preferences/` | `.md` (`bible.md`, `commentary.md`, `lexicon.md`) | Editable in-app (protected from delete/rename) |
| `bibles/` | `.md` | Yes (except `README.md`) |
| `export/` | `.md`, `.docx` | `.md` editable; `.md`/`.docx` manageable (except `README.md`) |
| `images/` | `.png`, `.jpg`, `.jpeg`, `.webp`, `.gif`, `.md` | `.md` editable; files manageable (except `images/timelines/**` & `README.md`) |
| `notes/` | `.md` | Yes (changes trigger `onNotesDiskChange()`) |
| `docs/` | `.md` | Read-only |

- The **Saved studies** drawer (`AgentFileTreeNode.vue`) renders folder/file icons, a live **Filter files…** search input, and full-row click to expand/collapse folders or open files.
- Files larger than **12 MiB** cannot be opened inline in the workspace reader.
- `ExportWorkspaceFile(rel)` copies a file into a short-lived temp directory under `/exports/<token>/<filename>` (auto-deleted after 15 minutes) and emits `export-ready` so the browser triggers a download.
- `ResolveAgentLink(href, label)` handles three link kinds (prioritizing explicit file links over verse references in display labels):
  1. `file` — workspace-relative paths, `file://` URLs, `~/...` paths, leading-slash workspace paths, and bare filenames for `.md`, `.png`, `.jpg`, `.jpeg`, `.webp`, `.gif`, and `.docx`.
  2. `bible` — parses `bible://BOOK.CH.VS` URIs or human-readable scripture references using `internal/parser.VerseParser`.
  3. `url` — external `http://`, `https://`, `mailto:`, or protocol-relative links.
- Run `/update-agents` in any CLI backend to refresh agent skills in the active workspace from `accordbible-agentic-workspace.zip` without overwriting user studies, notes, images, exports, or bibles.

All relative workspace paths are strictly sandboxed to the caller's active workspace (`agentic-workspace` or `agentic-workspace-custom`) against path traversal (`..`).

---

## 5. MCP Tool Catalog (`internal/ai/mcp_tools/`)

`GetMCPTools()` returns the embedded `mcp_data.json` catalog containing:
- **116 tool definitions** covering Bible retrieval (`retrieve_bible_verses`, `retrieve_bible_chapter`, `retrieve_bible_cross_references`, `retrieve_hebrew_or_greek_bible_verses`, `retrieve_interlinear_hebrew_or_greek_bible_verses`, `retrieve_verse_morphology`, `compare_bible_translations`), commentaries, lexical/theological study prompts, pastoral/sermon generation, and 66 book-scoped search tools (`search_genesis_only` … `search_revelation_only`) plus `search_the_bible`.
- **50 structured UI/parameter elements** (`elements`).
- Four embedded system prompt templates:
  - `prompts/system_tool_selection_full.md`
  - `prompts/system_tool_selection_lite.md`
  - `prompts/system_tool_selection_mini.md`
  - `prompts/system_tool_selection_mini_web.md`

---

## 6. Security: Token Gating vs. Local Open Mode

AccordBible Web protects server-hosted agents and workspace files in `web_server.go` using constant-time token comparison (`crypto/subtle.ConstantTimeCompare`).

### Access Modes
| Mode | Condition in `accordbibleweb.json` | Behavior |
| :--- | :--- | :--- |
| **Local Open Mode** | Both `custom_access_token` **and** `developer_access_token` are empty | Full access to `data_custom`, all installed agents, workspace files, and `/events` WebSocket without a token. **Use only on `localhost` or a trusted private LAN.** |
| **Public Multi-User Mode** | Either token is non-empty | Public visitors receive full Bible study and read-only tools. Server-hosted agents, workspace files, `/events` WebSocket, and `data_custom` require a valid token. |

### Tiered Agent Allowlists
| Token | Accepted Header / Query | Default Allowed Backends | Config Key / Env Var |
| :--- | :--- | :--- | :--- |
| **Custom Access Token** | `X-AccordBible-Custom-Token` or `?custom_token=` / `?token=` | `["agy", "codex"]` | `custom_access_agents` / `ACCORDBIBLE_CUSTOM_ACCESS_AGENTS` |
| **Developer Access Token** | `X-AccordBible-Agent-Token`, `Authorization: Bearer ...`, or `?agent_token=` / `?token=` | `["agy", "codex", "grok", "claude"]` | `developer_access_agents` / `ACCORDBIBLE_DEVELOPER_ACCESS_AGENTS` |

An empty `developer_access_agents` array grants access to all backends (`*`). Setting `"*"` or `"all"` in either list also grants all backends.

When a request is not permitted for all backends:
- `GetAgentBackends` and `GetWorkspaceBackends` filter their output to only allowed backend IDs.
- `GetAgentCatalog`, `ClearAgentSession`, and `StreamWorkspacePrompt` return HTTP `403 Forbidden` if the requested backend is outside the caller's allowlist.

### Gated RPC Methods (`agentOnlyMethods`)
The following 17 RPC methods require agent authorization (or Local Open Mode) and execute against `baseApp` so streaming state and the WebSocket event emitter are shared:

- `GetWorkspaceBackends`, `GetAgentBackends`, `GetAgentCatalog`, `ClearAgentSession`
- `RunAgentLookup`, `StreamWorkspacePrompt`, `CancelAIChat`
- `GetMCPTools`, `StreamAIChat`
- `ListWorkspaceFiles`, `ReadWorkspaceFile`, `ReadAgentFileLink`, `ResolveAgentLink`
- `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `RevealWorkspaceFile`, `ExportWorkspaceFile`

### Browser-Direct "Bring Your Own Agents" Bypass
If a visitor configures their own `remote_agent_url` (and optional `remote_agent_token` / `remote_agent_workspace`) in browser settings:
- `frontend/src/bridge/wails.ts` + `frontend/src/bridge/remoteAgentClient.ts` route all `AGENT_RPC_METHODS` (including `RunAgentLookup` → `POST /api/workspaces/:ws/lookup` with automatic CLI fallthrough) and the `/events` WebSocket **directly from the browser** to the user's Remote Agent Server (`accordbible/agents` or `remote-agent-server-client-app`).
- Clearing `remote_agent_url` and saving resets remote connection state and seamlessly switches back to the built-in web server agents.
- The public web server strips `remote_agent_url`, `remote_agent_token`, and `remote_agent_workspace` in `parseRequestSettings()` to prevent SSRF.

---

## 7. Frontend: `AiChatView.vue`

`frontend/src/components/ai/AiChatView.vue` provides the interactive chat UI with:
- Backend selector (auto-filtered by server token tier or Remote Agent Server availability).
- Collapsible **Persona and skill** selectors (searchable dropdowns loaded from `GetAgentCatalog`).
- **Saved studies** file drawer with Google Drive sync shortcut, create/rename/delete/edit Markdown notes, refresh, and export.
- Local conversation **History** menu, **New conversation**, **Clear**, **Export DOCX**, and **Share**.
- Live streaming rendering of assistant text, collapsible thinking/reasoning blocks, tool execution status lines, and clickable scripture/file links routed through `ResolveAgentLink`.
