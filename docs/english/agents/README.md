# AccordBible Agents (Web)

**AccordBible Agents** brings signed-in AI CLI agents (**Antigravity `agy`**, **Claude Code `claude`**, **Grok Build `grok`**, **Codex `codex`**), personas, skills, instant `/` Scripture lookups, and a workspace file browser (`studies/`, `preferences/`, `images/`, `notes/`, `export/`, `bibles/`) directly into **AccordBible Web**.

---

## Two Ways to Use Agents on AccordBible Web

AccordBible Web supports **two independent agent modes**. Choose whichever fits your setup:

### Option 1: Web Server Built-in Agents
Use the AI CLIs hosted directly on the AccordBible Web server—no extra server setup needed on your computer:

- **With a Custom Access Token**: Ask the web server administrator for a **Custom Access Token** and enter it in **Settings → Custom Access Token**. This unlocks the server's configured custom agents inside a dedicated isolated workspace (`~/accordbible/agentic-workspace-custom/`).
- **With a Developer Access Token**: Enter the **Developer Access Token** in **Settings → Developer Access Token** to unlock full server-hosted agents inside the developer workspace (`~/accordbible/agentic-workspace/`). *(If both tokens are entered, Developer Access takes precedence.)*
- **Self-Hosted Local Open Mode**: If you run `accordbible-web` locally on `localhost` or a trusted LAN with both tokens left empty, built-in agents are enabled automatically without entering any token.

> **Important:** Make sure **Bring Your Own Agents → Remote Agent Server URL** is **empty** if you want to use the web server's built-in agents. Clearing the URL and clicking **Save** immediately switches back to built-in server agents.

---

### Option 2: Bring Your Own Agents (Remote Agent Server)
Don't have a Custom or Developer Access Token on a public AccordBible Web site—or prefer to run your own AI CLIs and keep all generated study files on your own computer/server?

Use **Settings → Bring Your Own Agents** to connect your browser **directly** to your own Remote Agent Server (no Developer or Custom Access Token is required on the web host):

1. **Get or set up a Remote Agent Server**:
   - **Already have a Pairing URI?** Ask your server owner/developer for the `agentapp://connect?...` Pairing URI (or Server URL + Token).
   - **Set up your own server *(Recommended)*:** Follow the installation and startup guide at **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** (`accordbible-agent-server`, default port `33378`, automatic workspace & Bible database setup) — or read our [Bring Your Own Agents Setup Guide](remote_agent_server.md).
   - **Already running `remote-agent-server-client-app` (port `9420`)?** Simply add `~/accordbible/agentic-workspace` to your existing server's workspace list—no second server is needed.
2. **Connect in AccordBible Web**:
   - Open **Settings (gear icon) → Bring Your Own Agents**.
   - **Fastest:** Paste the **`Pairing URI`** (`agentapp://connect?url=...&token=...`) into **Paste Pairing URI** and click **Import URI**.
   - **Manual:** Enter **Remote Agent Server URL** and **Remote Agent Token**, click **Test & Load**, and select your **Remote Workspace** (`accordbible` is selected automatically).
   - Click **Save**.

---

## Complete Agents UI Guide

### Top Toolbar Controls

| Control | Icon | Action |
|---|---|---|
| **Backend selector** | Dropdown | Switch between `agy`, `claude`, `grok`, and `codex` (auto-filtered by token tier or remote server availability). |
| **Persona & Skill** | `tune` | Expand/collapse searchable **Persona** and **Skill** dropdowns loaded from the active CLI's workspace folder. |
| **Saved studies** | `folder` | Open the workspace file browser drawer (`studies/`, `preferences/`, `notes/`, `images/`, `export/`, `bibles/`). |
| **History** | `history` | Browse, resume, or delete saved conversations (each shows backend and timestamp). |
| **New conversation** | `add_comment` | Clear the active CLI session and start a fresh conversation. |
| **Clear** | `delete_sweep` | Clear the current conversation view. |
| **Export DOCX** | `download` | Export the current conversation to a `.docx` file. |
| **Share** | `share` | Share the conversation text via browser share/clipboard. |

---

### Input Toolbar Controls (Above the Prompt Box)

All compact action buttons sit in a single row directly above the prompt input:

1. **Quote highlight (`format_quote`)** — Quotes the **exact words you highlighted** (from the Bible pane, a study tool, or an Agent reply) along with the **exact verse reference** where the selection lives (not just the top scrolled verse).
   - Appears as a removable chip showing a preview of the quoted words and reference (e.g., `"lived with Laban" · Genesis 32:4`). Hover to preview the full quoted text.
   - Tip: You can also use **Quote in Agents** from the floating selection action bar, a verse context menu, or a search result.
2. **Quote this verse (`menu_book`)** — Fetches and attaches the **full text of the currently active Bible verse** (with version + reference label, e.g., `NET John 3:16`).
3. **Presets (`bolt`)** — Opens a one-tap menu of 10 contextual commands for the currently open book, chapter, and verse (in this exact order):

   | Menu Item | Sent Command | Execution Mode |
   |---|---|---|
   | **Bible** | `/bible <active_version> <ref>` | Instant lookup *(uses the active Bible pane's version, overriding `preferences/bible.md`)* |
   | **Book Analysis** | `/analysis <book>` | Instant baseline DB lookup |
   | **Chapter Summary** | `/summary <book> <chapter>` | Instant baseline DB lookup |
   | **Commentary** | `/commentary <fav_commentary> <ref>` | Instant DB lookup |
   | **Cross-references** | `/xrefs <active_version> <ref>` | Instant DB lookup |
   | **Morphology** | `/morphology <ref>` | Instant DB lookup |
   | **Interlinear** | `/interlinear <ref>` | Instant DB lookup |
   | **Hebrew/Greek** | `/original <ref>` | Instant DB lookup |
   | **Testimony** | `/testimony <ref>` | **Full AI CLI skill** (local DB + web search + Bible lookup + saves to `studies/`) |
   | **Application** | `/application <ref>` | **Full AI CLI skill** |

4. **Suggestion (`auto_awesome`)** — Opens ready-made AI study prompt presets. Selecting one automatically attaches the active verse (if no quote chip is present yet) and fills the prompt box so you can review, edit, and send:
   - **Full Analysis** — Exegesis covering historical context, structure, key themes, and theological significance.
   - **Structural Outline** — Sermon/teaching outline with main idea, 3–4 points with supporting verses, and application.
   - **Word Study** — Key Hebrew/Greek terms, lexical nuances, and cross-Scripture usage.
   - **Cross-references** — Synthesis of major OT/NT cross-references illuminating the passage.
   - **Practical Living** — Concise devotional reflection with takeaways, reflection questions, and prayer focus.
5. **Auto-scroll toggle** — Automatically scrolls to the bottom as the AI streams its reply (saved in `settings.auto_scroll`).

---

## Slash Commands (`/`), Direct Lookups & Bible Version Selection

Type `/` in the prompt box to open a scrollable autocomplete menu of every lookup, skill, and command file in the active CLI's folder (`Arrow Up` / `Arrow Down` to navigate, `Tab` or `Enter` to insert).

### Specifying Bible Versions in `/bible`
Put one or more installed Bible version abbreviations **right after `/bible` and before the reference** (case-insensitive, separated by spaces, commas, or semicolons):
- **Single version**: `/bible KJV John 3:16` or `/bible CUV John 3:16-18`
- **Multiple versions (comparison)**: `/bible KJV NET CUV John 3:16` or `/bible BSB, ESV Romans 8:1-4`
- **Default version**: `/bible John 3:16` uses `preferences/bible.md` (default `NET`).
- Any `.bible` file inside `~/accordbible/data/bibles/` or `~/accordbible/data_custom/bibles/` is recognized automatically by its filename stem.
- Tapping **Presets (`bolt`) → Bible** automatically passes the **active Bible pane's version**.

### Instant Direct Lookups vs. Full AI Agent Skills
- **Direct DB Lookups** (no AI model invoked): `/bible`, `/commentary`, `/xrefs`, `/lexicon`, `/morphology`, `/interlinear`, `/original`, `/search`, `/summary` (`/chapter-summary`), `/analysis` (`/book-analysis`). Executed directly via `internal/ai/retriever.go` on the web server (or `POST /api/workspaces/:ws/lookup` in Bring Your Own Agents mode).
- **Full AI CLI Skills**: `/testimony`, `/application`, `/update-agents`, sermon/devotion workflows, and any freeform question always run through the active AI CLI so it executes the full `SKILL.md` workflow.

---

## Live Execution Panels, Links & Saved Studies (`folder`)

- Three collapsible live panels stream progress while running: **Thinking Monologue**, **Tool Execution**, and **System Log**.
- **Smart Links**: Clicking Bible references opens them in the Bible pane; clicking generated `.md` studies or images (even when the link text mentions a verse) opens them directly in the workspace reader.
- **Saved studies**: Browse, filter (`Filter files…`), create, edit, rename, delete, and export workspace files (`studies/`, `preferences/`, `images/`, `export/`, `bibles/`, `notes/`), with folders and items sorted by most recently modified. Developer and custom workspaces remain strictly isolated (`agentic-workspace/` vs. `agentic-workspace-custom/`).
- **Updating Skills (`/update-agents`)**: Refreshes agent skills from `accordbible-agentic-workspace.zip` while preserving user files; when run from `agentic-workspace`, it also updates a sibling `agentic-workspace-custom` directory if present.

---

## Keyboard Shortcuts & Developer Reference

- `Ctrl + S` / `Cmd + S`: Save open note in edit mode, or send prompt in chat
- `Ctrl + Enter` / `Cmd + Enter`: Send prompt

| Aspect | Implementation |
|---|---|
| **UI Components** | [AiChatView.vue](../../../frontend/src/components/ai/AiChatView.vue), [AgentFileTreeNode.vue](../../../frontend/src/components/ai/AgentFileTreeNode.vue), [SettingsDialog.vue](../../../frontend/src/components/common/SettingsDialog.vue) |
| **Selection Helper** | `selectionForSearchWithArea()` in `frontend/src/composables/useBibleEvents.ts` (returns `{ text, area, bcv }` for `quoteHighlight()`) |
| **Direct Lookup Router** | `internal/ai/retriever.go` (`localRetrievers` — excludes `/testimony`, `/application`, and non-lookup skills) |
| **Browser-Direct Remote Client** | `frontend/src/bridge/remoteAgentClient.ts` + `frontend/src/bridge/wails.ts` (`POST /api/workspaces/:ws/lookup`, `/chat/stream`, `/events` WebSocket) |
| **Workspace Isolation** | `web_server.go` (`workspaceForAccess`) + `workspace_files.go` (`workspaceSharesNotesDir()` guards `onNotesDiskChange()`) |

---

## More Documentation

- **[Bring Your Own Agents / Remote Agent Server Setup](remote_agent_server.md)**
- **[AccordBible Agents Server Repo (`accordbible/agents`)](https://github.com/accordbible/agents)**
- **[Technical Architecture & Token Gating Reference](accordbible_agents.md)**
