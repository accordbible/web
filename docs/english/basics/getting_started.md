# Getting Started

**AccordBible** runs on **Web**, **Desktop**, and **Mobile (Android & iOS)** with the same core Bible study engine—100+ translations, original-language editions (`AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`, `ARLXX*`), morphology, Strong's tooltips, 30+ commentaries, cross-references, maps, family graphs, audio/podcasts, and Markdown notes.

This guide walks you through starting on each platform and covers the architectural differences under the hood.

---

## User Guide

### 1. Getting Started on AccordBible Web

1. **Open the URL** in any modern browser (Chrome, Safari, Firefox, or Edge). No installation is required.
2. **Choose your language & theme**: Click the **Settings** gear icon (top right) to pick **English** (`eng`), **繁體中文** (`tc`), or **简体中文** (`sc`), toggle **Dark Mode**, and adjust font size, line height, and reading width.
3. **Start reading & studying**:
   - **Desktop/Tablet (`>= 768px`)**: Opens in a two-pane split view (**Bible** on the left, **Commentary** on the right).
   - **Phone (`< 768px`)**: Opens in single-pane **Bible** view. Use the bottom bar to switch between **Bible**, **Split**, **Tools**, your **Favorite Tool**, and **More** (Left Drawer).
4. **Add access tokens (optional)**: If your Web server locks custom resources or server-side AI agents behind tokens, enter them in **Settings → Web Access Tokens**. You can also pass `?custom_token=...` (or `?token=...`) once in the URL to save your Custom Access Token automatically.
5. **Back up your notes**: Notes are stored locally in your browser's `IndexedDB`. Use **Export Notes Zip** periodically, or click **Settings → Cloud Notes Sync → Connect Google Drive** when enabled on the server.

> [!NOTE]
> On AccordBible Web, core Bible, commentary, lexicon, and audio libraries are managed by the server operator. Public visitors cannot trigger server-side downloads or app self-updates.

### 2. Getting Started on AccordBible Desktop

1. **Launch AccordBible**: On first run, **Library Setup** automatically checks `~/accordbible/data/` and downloads required modules (existing files from AccordBible Web or UniqueBible are detected and preserved without re-downloading).
2. **If macOS blocks an unsigned build**: Right-click `AccordBible.app` → **Open**, or run `xattr -cr /Applications/AccordBible.app`.
3. **Offline use**: Once downloaded, reading, tooltips, commentaries, cross-references, lexicons, dictionaries, maps, notes, and exports work 100% offline.
4. **Updates**: Desktop checks GitHub for app updates on launch (unless `check_app_on_launch` is `false`) and offers **Settings → Rescan Data** and library/audio management.

### 3. Getting Started on Mobile (Android & iOS)

#### Data Storage Locations
- **Android**:
  - **Fresh install (default)**: Libraries download to app-private `filesDir/biblemate` (`/data/user/0/org.accordbible.mobile/files/biblemate`)—no extra storage permission needed.
  - **Pre-existing `Documents/biblemate`**: If `/storage/emulated/0/Documents/biblemate` already exists and is readable, Mobile uses it directly (`data/`, `data_custom/`, `notes/`). On Android 11+, missing `MANAGE_EXTERNAL_STORAGE` prompts Android Settings and temporarily falls back to `filesDir/biblemate`.
- **iOS**:
  - Libraries live in the app's **Documents** container, visible in Apple **Files** (**On My iPhone / iPad → AccordBible**). Either let **Library Setup** download them or copy `data/`, `data_custom/`, and `notes/` via Files/Finder.

#### Mobile Navigation Tips
- **Tap** any Hebrew/Greek word or Strong's link to open the **bottom-sheet Tooltip** and highlight matching words/clauses.
- **Long-press** (or tap the verse menu) to open the **Verse Context Menu** (bookmarks, highlights, notes, commentary, morphology, quote in AI).
- **Rotate or unfold** to a tablet width (`>= 768px`) to unlock the split workspace and Multi-Tool columns.

### 4. First-Run Workflow: Quick Tour

1. **Jump to a passage**: Click **Quick Search** (`Ctrl+F` / `Cmd+F`), type `John 3:16` or `創 1:1`, and press `Enter`.
2. **Open a parallel Bible or tool**: Open the **Left Drawer** (`menu`), toggle the target between **Bible Area** and **Tool Area**, and pick a version or tool.
3. **Enable synchronized scrolling**: Ensure the **Sync** button (`sync`) in the top toolbar is active so navigating in Area 1 updates Area 2 (`Commentary`, `Morphology`, `Xrefs`, `Treasury`, `Indexes`, `Notes`, etc.).
4. **Save a passage**: Open the **Share** dialog (click the brand title on Desktop or **Share → URL & QR Code** in the Left Drawer) to copy a shareable web URL, an `accordbible://` deep link, or scan a QR code.

### 5. Optional: Enable Semantic Search (Ollama)

Semantic search ranks verses and study articles by *meaning* using vector embeddings in `data/vectors/*.db`:

1. Install [Ollama](https://ollama.com/download) and pull the multilingual embedding model:
   ```bash
   ollama pull paraphrase-multilingual
   ```
2. If running Ollama on another machine on your LAN, start it with `OLLAMA_HOST=0.0.0.0:11434 ollama serve`.
3. Configure the server URL in your platform's settings (`http://127.0.0.1:11434` by default on Desktop; LAN IP such as `http://192.168.1.10:11434` on Mobile; server-configured on Web).

---

## Developer Reference

### Web Startup & Boot Sequence (`App.vue` + `wails.ts`)

1. **`initBridge()`** (`frontend/src/bridge/wails.ts`):
   - Checks `window.location.search` for `?custom_token=` or `?token=` and persists it to `localStorage` (`accordbible_web_custom_token`).
   - Calls `GET /api/web/capabilities` to set `serverLocalOpenMode`.
   - Connects the WebSocket `/events` stream if a Remote Agent Server, access token, or `local_open_mode` is active.
2. **`App.vue` `onMounted`**:
   - Registers listeners for `resize`, `keydown` (`onNavKey`), `bm-open-share`, document click tooltip cleanup, `setupGlobalBibleEvents`, `initTooltipListeners`, and `initOriginalHighlightListeners`.
   - Subscribes to Go events: `deeplink`, `library-progress`, `module-progress`.
   - Fetches `GetSettings` and `GetTranslations` in parallel, applies saved FAB positions and theme, then runs `finishBoot()`.
3. **`finishBoot()`**:
   - Calls `store.init()`, which fetches `GetMediaBaseURL`, `GetSettings`, `GetResources`, `GetTranslations`, `GetBooksData`, `GetHighlightPalette`, and `GetCRBooks` in parallel.
   - Restores `area1Tabs` / `area2Tabs` (filtering out legacy `PickBible` / `PickTool` placeholders and deduplicating tab IDs via `assignUniqueTabIds`).
   - Maps legacy Area 2 tab titles (`Chat`, `Partner`, `Agent`, `Workspace`) to `Agents`.
   - On phones (`$q.screen.width < 768`), switches layout to `1` if unset or `2`.
   - Calls `TakePendingDeepLink` (in Web mode, parses `window.location.search` via `ParseDeepLink`) and applies it with `store.applyDeepLink()`.
   - Calls `reviewAppUpdate(false)` (only triggers a prompt if `check_app_on_launch !== false` and backend reports `available`).

### Platform Comparison for Developers

| Capability | Web (`wails.ts`) | Desktop / Mobile |
|---|---|---|
| **Settings Persistence** | `GetSettings` merges server defaults with `localStorage['accordbible_web_settings_v1']`; `SaveSettings` writes only to `localStorage`. | Persisted on local disk by Go backend. |
| **Notes Persistence** | Intercepted by `handleLocalNotesRPC()` in `frontend/src/bridge/notesIdb.ts` (`IndexedDB` DB `accordbible_notes_v1`). | Read/written as Markdown files in `notes/`. |
| **Library Preparation** | `PrepareLibrary` returns `{ downloaded: 0, upgraded: 0, skipped: 0, errors: [] }`. | Checks manifest and downloads/updates modules. |
| **Audio / Module Lists** | `ListBibleAudio` and `ListInstallableModules` return `[]`. | Lists downloadable audio/modules from catalog. |
| **Deep Link Handling** | `TakePendingDeepLink` calls `ParseDeepLink` with `window.location.search`. | Delivered from OS URL scheme handler (`accordbible://`). |
| **External URLs** | `window.open(url, '_blank', 'noopener,noreferrer')`. | OS default browser. |
| **Fullscreen** | `document.documentElement.requestFullscreen()` / `document.exitFullscreen()`. | Native window fullscreen API. |
| **Exports** | Auto-downloads files returned under `/exports/...`. | Writes to local export directory. |

### Deep Link Query Parameters (`store.applyDeepLink`)

Deep links work identically on Web (`/?bbt=NET&bb=43&bc=3&bv=16&tool=commentary`) and Desktop/Mobile (`accordbible://?...`):

- `bbt`, `bb`, `bc`, `bv` — Area 1 Bible code, book, chapter, verse (`hasPassage`).
- `tool`, `tbt`, `tb`, `tc`, `tv`, `tq` — Area 2 tool title, tool Bible code, passage (`hasToolPassage`), and query.
- `l` — Layout mode (`1`, `2`, or `3`).
- Additional fields handled by `applyDeepLink`: `lang` (`eng`/`tc`/`sc`), `setDark` / `dark`, `setSync` / `sync`, `fontSize`, `primaryColor`, `secondaryColor`, `negativeColor`.

### Key Store Methods (`appStore.ts`)

- `init()` — Hydrates store state from backend RPCs and local storage.
- `rescanResources()` — Calls `RescanResources` RPC and updates `store.resources`.
- `applyDeepLink(link)` — Applies parsed deep link state to layout, theme, Area 1, and Area 2.
- `ensureDefaultTabs()` — Guarantees at least one tab in both Area 1 (`NET Gen 1` or `primary_bible`) and Area 2 (`Commentary`).
- `askLibrary()` / `askAudio(label)` / `askAppUpdate()` — Increment reactive nonces watched in `App.vue`.
