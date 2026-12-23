# AccordBible Documentation (Desktop, Web & Mobile)

Complete **User Guides** (step-by-step workflows, UI tours, tips, and shortcuts) and **Developer References** (components, composables, store state, Go RPCs/endpoints, SQLite tables, and maintenance notes) for **AccordBible**. Every single feature has its own dedicated guide.

---

## Where to Start

| I want to... | Go to |
| :--- | :--- |
| Get started quickly on Desktop, Web, or Mobile | [Getting Started](basics/getting_started.md) |
| Understand the split workspace, tabs, and responsive UI | [Layout & Responsive Workspace](layout/README.md) |
| Customize every preference, font, theme, audio, or sync option | [Settings Guide](settings/README.md) |
| Read translations & original-language modes (`ORB`–`OLB`) | [Bible Translations](bibles/bible_translations.md) · [Original Languages](bibles/original_language_bibles.md) |
| Explore every single study tool (one guide per feature) | [Study Tools](#study-tools) |
| Set up or troubleshoot Google Drive notes sync (Web) | [Google Drive Notes Sync (Web)](integrations/google_drive_notes_sync.md) |
| Use server-hosted or Bring-Your-Own AI Agents | [AccordBible Agents](agents/accordbible_agents.md) · [Remote Agent Server](agents/remote_agent_server.md) |
| Self-host with Docker or configure `accordbibleweb.json` | [Deployment & Configuration](development/deployment_and_config.md) |
| Understand the shared Go + Vue 3 engine and web architecture | [Architecture](development/architecture.md) · [Web Architecture](development/web_architecture.md) |

---

## For Users

### Interface, Basics & Settings
- [Getting Started](basics/getting_started.md) — First run & core study workflow across Desktop, Web, and Mobile
- [Layout & Responsive Workspace](layout/README.md) — Two-pane split view, Multi-Tool, mobile bottom bar, Focus Mode, `localStorage` & `IndexedDB`
- [Navigation, Quick Search & Shortcuts](basics/navigation_and_shortcuts.md) — Jump box, `>` command palette (`Ctrl+K`/`Cmd+K`), customizable shortcuts, bookmarks, history
- [Languages, Fonts & Appearance](basics/languages_and_fonts.md) — English / 繁體中文 / 简体中文 UI, Hebrew/Greek fonts, Dark/Light themes
- [Settings Guide](settings/README.md) — Complete reference for every section of `SettingsDialog`
- [FAQ & Troubleshooting](basics/faq.md)

### Bibles & Original Languages
- [Bible Translations & Reader Features](bibles/bible_translations.md) — Reader UI, context menu, selection action bar, highlights, sync scroll, tooltips, print/export
- [Original-Language Modes (`ORB`–`OLB`)](bibles/original_language_bibles.md) — `AHGB`, `ARLXX`, interlinear/parallel/discourse/linear modes, original-word & LXX highlighting

### Study Tools *(one guide per feature)*
- [Bible Commentary](tools/tool_commentary.md)
- [Book Analysis](tools/tool_analysis.md)
- [Chapter Summary](tools/tool_summary.md)
- [Cross-References](tools/tool_xrefs.md)
- [Treasury of Scripture Knowledge (TSKe)](tools/tool_treasury.md)
- [Word Morphology](tools/tool_morphology.md)
- [Indexes & Vocabulary (`BookIndex`, `ChapterIndex`, `Indexes`)](tools/tool_indexes.md)
- [Chapter & Verse Comparison](tools/tool_comparison.md)
- [Bible Audio & Podcast](tools/tool_audio_podcast.md)
- [Bible Timelines](tools/tool_timelines.md)
- [Bible Chronology](tools/tool_chronology.md)
- [Bible Reading Plan](tools/tool_reading_plan.md)
- [Books Library](tools/tool_books.md)
- [Notes, Notepad & Sync](tools/tool_notes_notepad.md)
- [Study Hub](tools/tool_study_hub.md) — Highlights, `#tags`, SRS memory verses & named study sessions
- [Multi-Tool Workspace](tools/tool_multi_tool.md)
- [Word Lookup & Offline TTS](tools/tool_word_lookup.md)
- [Bible Maps](tools/tool_maps.md)
- [Journey Builder](tools/tool_journey.md)
- [Family Tree & Relationship Graphs](tools/tool_family_graph.md)
- [Bible Names Directory](tools/tool_bible_names.md)
- [Collections: Promises & Parallels](tools/tool_collections.md)
- [Parousia Event Timeline](tools/tool_parousia.md)
- [Library Setup & Manage Modules](tools/tool_manage_modules.md)

### Search & Reference
- [Bible Verse Search](search/verse_search.md) — Smart Search (BM25 + WordNet/MOEDict), regex, boolean, morphology search
- [Study & Reference Search](search/study_and_reference_search.md) — Topics, Characters, Locations, Dictionaries, Encyclopedias, Lexicons

### Agents & Integrations
- [AccordBible Agents](agents/accordbible_agents.md) — Server-hosted `agy`, `codex`, `grok`, `claude`, workspace files, MCP tools & token gating
- [Remote Agent Server (Bring Your Own Agents)](agents/remote_agent_server.md) — Direct browser-to-agent setup
- [Google Drive Notes Sync Setup & Troubleshooting (Web)](integrations/google_drive_notes_sync.md)
- [Deep Links & Local API](integrations/deep_links_and_local_api.md)
- [Custom Resources (`data_custom/`)](integrations/custom_resources.md)

---

## For Developers & Self-Hosters

- [Shared Cross-Platform Architecture](development/architecture.md) — Desktop, Mobile, and Web shared Go + Vue 3 engine
- [Web Architecture (`ForWebRequest`, Security & Cookies)](development/web_architecture.md) — Stateless multi-tenancy, token gating, RPC bridge, encrypted cookies
- [Deployment & Configuration (`accordbibleweb.json` & Docker)](development/deployment_and_config.md) — Every config key, CLI flag, env var, Docker Compose, reverse proxy
- [Building & Testing](development/building_and_testing.md) — Local builds, `scripts/build_all.sh`, automated tests
- [Data & API Reference](development/data_and_api.md) — SQLite databases, `internal/db`, RPC catalog, WebSocket events
- [Project Structure](development/project_structure.md) — Annotated map of Go packages, `frontend/src/`, and `docs/`
