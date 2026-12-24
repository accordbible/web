# Layout & Browser Experience

**AccordBible Web** delivers the full AccordBible study interface inside any modern desktop, tablet, or mobile browser—with **zero installation**, responsive single- and split-pane layouts, and **per-visitor browser storage**.

---

## User Guide

### Screen-Size Adaptations

AccordBible automatically adapts its shell based on viewport width (`$q.screen.width < 768`) and orientation (`window.innerWidth < window.innerHeight`):

| Screen Class | Breakpoint | Default Layout & Navigation |
|---|---|---|
| **Desktop & Wide Screens** | `>= 768px` | Full top toolbar (brand title, Back/Forward, Quick Search, Bookmarks, Bible Menu, Compare Chapter, Multi-Tool, Notes toggle, Favorite Tool, Sync toggle, Layout buttons `1` / `Split` / `2`, Fullscreen, Settings), resizable two-pane split workspace, hover tooltips for Hebrew/Greek words, and keyboard shortcuts. |
| **Tablets & Foldables** | `>= 768px` (touch) | Same resizable two-pane split view as Desktop. Switches splitter orientation to **horizontal (top/bottom)** when the viewport is in portrait mode (`innerWidth < innerHeight`) and **vertical (left/right)** in landscape. |
| **Phones** | `< 768px` | Compact top toolbar (menu drawer, Back, Quick Search, Bookmarks, Bible Menu, Settings) and a dedicated **bottom footer navigation bar** with 5 tabs: **Bible**, **Split**, **Tools**, **Favorite Tool**, and **More** (opens the Left Drawer). Forces Layout `1` (Bible Area Only) on initial launch if layout was unset or `2`. |

---

### The Three Layout Modes

Switch layouts from the top toolbar (`looks_one`, `vertical_split`, `looks_two`), the phone bottom navigation bar, or keyboard shortcuts:

1. **Bible Area Only (`layout = 1`)** — Shortcut: `Ctrl+B` / `Cmd+B`  
   Full-width Scripture reading view (or `CompareChapter` if `compare_chapter_in_bible_area` is enabled).
2. **Bible + Tool Areas (`layout = 2`, default on Desktop)** — Shortcut: `Ctrl+Y` / `Cmd+Y`  
   Resizable split view with the **Bible Area** (`data-bm-area="1"`) on the left/top and the **Tool Area** (`data-bm-area="2"`) on the right/bottom. Drag the separator anywhere between `15%` and `85%`. The ratio is persisted in browser `localStorage` (`bm-split`).
3. **Tool Area Only (`layout = 3`)** — Shortcut: `Ctrl+T` / `Cmd+T`  
   Full-width workspace for Study Tools, Multi-Tool Workspace (`1`–`5` columns), Notes, Search, or AccordBible Agents.

---

### Workspace Tour

#### Top Header (`q-header`)
Hidden automatically when **Focus / Minimal Mode** is active.
- **Menu (`menu`)**: Toggles the Left Menu Drawer (`Ctrl+D` / `Cmd+D`).
- **Brand Title (`AccordBible` / `同心聖經` / `同心圣经`)**: Hidden on phones; clicking opens the **Share URL & QR Code** dialog.
- **History (`arrow_back` / `arrow_forward`)**: Steps through `navBack` / `navForward` (`Alt+Left` / `Alt+Right`; Forward button hidden on phones).
- **Quick Search**: Universal command bar, reference jumper, and `>` command palette (`Ctrl+F` / `Cmd+F`, `Ctrl+K` / `Cmd+K`).
- **Bookmarks & History (`bookmarks`)**: Opens `LibraryDialog`.
- **Bible Menu (`menu_book`)**: Opens `BibleSelectionDialog` (`Ctrl+O` / `Cmd+O`).
- **Desktop-only quick actions**: Chapter Comparison (`compare`), Multi-Tool Workspace (`dashboard`, `Ctrl+M` / `Cmd+M`), Note Markers toggle (`edit_note` / `edit_off`), Favorite Tool button (default `Xrefs`), Sync Scroll toggle (`sync` / `sync_disabled`), Layout Mode group (`1` / `Split` / `2`), and Fullscreen toggle (`Ctrl+W` / `Cmd+W`).
- **Settings (`settings`)**: Opens `SettingsDialog`.

#### Left Menu Drawer (`LeftDrawer.vue`, width `260px`)
Slide-out navigation containing:
- **Bible Area / Tool Area Target Toggle**: Decides whether clicking a Bible version opens it in Area 1 or Area 2 (`store.bibleSelectTargetArea`).
- **Bible Modes**: Primary Bible, Secondary Bible, optional **AHGB** group (`show_ahgb_bibles`, default on), optional **ARLXX** group (`show_arlxx_bibles`), optional **ARLXX-a** group (`show_arlxx_a_bibles`), and **More Bibles** picker.
- **Study Tools**: Book/Chapter/Verse Indexes, Book Analysis, Chapter Summary, Cross-references, Treasury, Commentary, Morphology, Chapter Comparison, Verse Comparison, Bible Timelines, Bible Chronology, Bible Audio, Bible Podcast, Bible Reading Plan, Books, Book/Chapter/Verse Notes, Notepad, Study Hub, and Multi-Tool Workspace.
- **Search Tools**: Verses, Parallels, Promises, Topics, Relationships, Characters, Maps, Journey, Locations, Dictionaries, Encyclopedia, Lexicons.
- **AccordBible Agents**: Focuses the AI Agents tab (`Ctrl+G` / `Cmd+G`).
- **Bookmarks**: Shows up to the 10 most recent saved bookmarks.
- **Share**: URL & QR Code, Share/Print Bible Area Only, Tool Area Only, or Bible + Tool Areas.
- **Information**: Source code link, localized Documentation link, and Keyboard Shortcuts dialog.

#### Tab Bars (Area 1 & Area 2)
- Both areas support multiple tabs kept alive in memory (`keep-alive-max="24"`).
- **Area 1 (`Bible Area`)**: `+` adds a Bible tab; `⋮` menu provides **Move tab left**, **Move tab right**, **Close Others**, and **Share Bible Tab**.
- **Area 2 (`Tool Area`)**: Includes three quick-add menus (**Add Parallel Tab**, **Add Tool Tab**, **Add Search Tab**) plus `⋮` menu (**Move tab left**, **Move tab right**, **Close Others**, and **Share Tool Tab**).
- **Keep Audio Playing (`keep_audio_playing`)**: When enabled, `Audio`, `Podcast`, and `MultiTool` tabs are parked off-screen (`.bm-media-park`) instead of unmounted when switching tabs, so playback continues uninterrupted.

#### Floating Action Buttons
- **Focus / Minimal Mode Button (`FloatingMinimalButton.vue`)**: Toggleable via `show_focus_button` (default on). Draggable anywhere on screen; tapping hides/shows the header, phone footer, and tab bars (`.bm-minimal-hide`). Position is saved in `localStorage` (`bm-minimal-btn-pos`), state in `bm-minimal`.
- **Optional Floating Bible Menu Button**: Enabled via `bible_select_button`; draggable, saved in `settings.bible_select_button_pos`.
- **Optional Floating Swap Layout Button**: Enabled via `layout_swap_button`; cycles layouts `1 → 2 → 3 → 1`, draggable, saved in `settings.layout_swap_button_pos`.

---

### Where Your Data Lives (Web vs Desktop vs Mobile)

| Data Type | AccordBible Web | AccordBible Desktop | AccordBible Mobile (Android / iOS) |
|---|---|---|---|
| **Settings, Tabs, Bookmarks, Highlights, History** | Browser `localStorage` (`accordbible_web_settings_v1`) | `~/accordbible/accordbible.json` | App data dir (`filesDir/biblemate` or `Documents/biblemate` on Android; Files app `Documents/` on iOS) |
| **Notes, Notepad & Topic Notes** | Browser `IndexedDB` (`accordbible_notes_v1`, object store `notes`) | Plain Markdown files in `~/accordbible/agentic-workspace/notes/` | Plain Markdown files inside mobile `notes/` folder |
| **Access Tokens** (`custom` / `agent`) | Browser `localStorage` (`accordbible_web_custom_token`, `accordbible_web_agent_token`) | Local config (`developer_data_token`) | Local config (`developer_data_token`) |
| **Google Drive OAuth Session** | Encrypted `HttpOnly; SameSite=Lax` cookie (`accordbible_gdrive`) via Web OAuth callback (`/auth/google/callback`) | Desktop loopback callback (`http://127.0.0.1:33355/auth`) | Mobile OAuth config |
| **Core Library Modules** | Shared read-only server library managed by operator (`PrepareLibrary` is a no-op; `ListBibleAudio` / `ListInstallableModules` return `[]`) | Downloaded & updated locally in `~/accordbible/data/` | Downloaded locally via Library Setup |
| **Exports (`.txt`, `.md`, `.docx`, `.xlsx`, `.png`)** | Triggered as browser downloads from `/exports/...` | Saved locally | Saved / shared on device |

> [!TIP]
> Even if a public Web server does **not** configure Google Drive OAuth, **notes remain 100% functional** in your browser's `IndexedDB`. Use **Export Notes Zip** regularly for backups, or connect Google Drive when the server enables it.

---

### Optional: Bring Your Own Agents on the Web

Even on a public Web instance where server-side AI agents require a Developer Access Token, you can connect your own remote agent server directly from **Settings → Bring Your Own Agents**:
- Enter `remote_agent_url` (and optional `remote_agent_token`).
- Your browser communicates **directly** with your remote server via `POST /rpc/{method}` and WebSocket `/events`. Requests never pass through the public web host.
- See [Remote Agent Server Setup](../agents/remote_agent_server.md).

---

## Developer Reference

### Key Components & Files

| File | Responsibility |
|---|---|
| [App.vue](file:///Users/admin/dev/web/frontend/src/App.vue) | Root `q-layout`, header toolbar, `q-splitter`, Area 1/2 tab bars & `q-tab-panels`, media-parking layer (`.bm-media-park`), floating action buttons, phone `q-footer`, global keyboard handler (`onNavKey`), Share/QR dialogs, and boot sequence. |
| [LeftDrawer.vue](file:///Users/admin/dev/web/frontend/src/components/layout/LeftDrawer.vue) | Left navigation drawer (`260px`), Bible Area/Tool Area target toggle, dynamic Bible mode groups, Study/Search tool lists, Agents link, recent Bookmarks, Share section (`URL & QR Code` on all platforms; `Bible Area Only`, `Tool Area Only`, and `Bible + Tool Areas` hidden on Web via `v-if="!isWebMode"`), external links, and Shortcuts trigger. |
| [FloatingMinimalButton.vue](file:///Users/admin/dev/web/frontend/src/components/common/FloatingMinimalButton.vue) | Draggable fixed circular FAB (`z-index: 7000`, `42×42px`) that toggles `store.minimalMode` and persists coordinates to `localStorage`. |
| [wails.ts](file:///Users/admin/dev/web/frontend/src/bridge/wails.ts) | Multi-tenant Web bridge implementing `callGo()`, `onGoEvent()`, `fetchWebCapabilities()`, local settings interception, IndexedDB notes routing, remote agent bypass, `/exports/` browser download triggering, and WebSocket `/events` management. |
| [notesIdb.ts](file:///Users/admin/dev/web/frontend/src/bridge/notesIdb.ts) | Browser-local `IndexedDB` (`accordbible_notes_v1`) notes persistence and local RPC handler (`handleLocalNotesRPC`). |
| [appStore.ts](file:///Users/admin/dev/web/frontend/src/stores/appStore.ts) | Pinia store managing tabs, layout, theme, history, bookmarks, highlights, sync scroll, deep links, and minimal mode. |

### Important Store Fields & Actions (`useAppStore`)

- **Layout & Chrome State**: `ready`, `leftDrawerOpen`, `settingsDialogOpen`, `shortcutsDialogOpen`, `libraryDialogOpen`, `bibleSelectDialogOpen`, `bibleSelectTargetArea` (`1 | 2`), `syncScrollEnabled`, `windowFullscreen`, `minimalMode`.
- **Tab State**: `area1Tabs`, `area2Tabs`, `activeArea1Tab`, `activeArea2Tab`, `tabCounter1`, `tabCounter2`.
- **Actions**: `setLayout(1 | 2 | 3)`, `swapLayout()`, `setMinimalMode(on)`, `toggleMinimalMode()`, `setWindowFullscreen(on)`, `setBibleTargetArea(1 | 2)`, `openInArea1(...)`, `openInArea2(...)`, `openInNextArea2(...)`, `moveTab(area, dir)`, `closeTab(area, id)`, `closeOtherTabs(area)`, `focusAgents(payload)`, `focusNotes(opts)`.

### Storage Keys (`localStorage` & `IndexedDB`)

| Key / Database | Purpose |
|---|---|
| `accordbible_web_settings_v1` | JSON blob of all user settings, `tabs_state`, bookmarks, highlights, and reading history. |
| `accordbible_web_custom_token` | Optional Custom Access Token sent via `X-AccordBible-Custom-Token` header and `?custom_token=` WS query. |
| `accordbible_web_agent_token` | Optional Developer Access Token sent via `X-AccordBible-Agent-Token` header and `?agent_token=` WS query. |
| `bm-split` | Splitter ratio percentage (`15`–`85`, default `50`). |
| `bm-minimal` | Focus / Minimal Mode flag (`'1'` or `'0'`). |
| `bm-minimal-btn-pos` | JSON `{ "x": number, "y": number }` coordinates for `FloatingMinimalButton`. |
| `accordbible_notes_v1` (IndexedDB, v1) | Object store `notes` keyed by `path` (`{ path, content, updated_at }`). |

### Web Bridge RPCs & HTTP Endpoints

- `GET /api/web/capabilities` — Returns `WebCapabilities` (`is_web`, `local_open_mode`, `custom_authorized`, `agent_enabled`, `agent_authorized`, `google_configured`, `google_connected`, `google_redirect_uri`).
- `POST /rpc/{method}` — Stateless multi-tenant Go RPC. Passes `X-AccordBible-Custom-Token`, `X-AccordBible-Agent-Token`, and base64-encoded `X-AccordBible-Settings` (compact subset: `ui_language`, lexicons, clause/discourse/LXX parallel translations, `verses_limit`, `lxx_pair_min_conf`).
- `WS /events` — Server-sent event stream (opened only when a Remote Agent Server, access token, or `local_open_mode` is active).
- `GET /exports/{file}` — Auto-downloaded via temporary `<a>` element when any export RPC (`ExportTXT`, `ExportMarkdown`, `ExportDOCX`, `ExportXLSX`, `ExportJourneyPNG`, `ExportTimeline`, `ExportWorkspaceFile`) returns a path starting with `/exports/`.
- **Web-native overrides in `wails.ts`**: `OpenExternalURL` (`window.open`), `SetFullscreen` (`requestFullscreen` / `exitFullscreen`), `TakePendingDeepLink` (calls `ParseDeepLink` on `window.location.search`), `EncodeQR` (generates passage QR code as a data URL).

### CSS Classes & Safe-Area Support

- `.bm-chapter` — Applies `--bm-line-height` (default `1.6`) and `--bm-max-reading-width` (default `none`).
- `.bm-minimal-hide` — Hidden when `body.bm-minimal` is toggled on.
- `.bm-media-park` — Positions kept-alive audio/podcast/MultiTool panels at `left: -10000px; width: 1px; height: 1px; overflow: hidden; pointer-events: none;`.
- `:root.bm-ios .bm-mobile-header` / `.bm-mobile-footer` — Applies `env(safe-area-inset-top)` and `env(safe-area-inset-bottom)` for iOS notched devices.

### Extending the Layout

1. **Adding a new Area 2 tool component**: Register an async import in `App.vue`, add a `v-else-if="t.title === 'YourTool'"` panel inside Area 2 `q-tab-panels`, add its metadata to `frontend/src/utils/toolMenu.ts` (`toolLabel`, `toolIcon`, `studyToolIds` or `searchToolIds`), and add a caption fallback in `defaultTabKey` in `appStore.ts`.
2. **Adding a new drawer Bible mode**: Extend `bibleModes` in `LeftDrawer.vue` and ensure the version code is included in the `readers` array in `App.vue` and `appStore.ts` if it uses a custom reader view.
