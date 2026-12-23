# Library Setup, Bookmarks & Manage Modules

AccordBible manages your offline library and personal reading state through three cohesive dialogs: **Manage Modules** (install/delete optional Bibles, Commentaries, and Books on demand), **Library Setup** (automatic first-run/update download progress overlay), and **Bookmarks & History** (quick access to saved bookmarks, highlights, and reading history).

---

## User Guide

### 1. Manage Modules (`ManageModulesDialog`)
Keep your installation lean or expand your library anytime without manually copying files:
1. Open **Settings → Manage Modules**.
2. Choose a category tab: **Bibles**, **Commentaries**, or **Books**.
3. Toggle **Installed** to view only modules already on your device, or type in **Filter modules…** to search by name.
4. Click the **Refresh** (`refresh`) icon in the header to fetch the latest module catalog from GitHub.
5. Click **Install** (`download`) to download and extract a module (your resource lists refresh automatically).
6. Click **Delete** (`delete`) on any non-Core installed module to free disk space (confirmation dialog shows the module size).

**Badges explained:**
- **Core** — Starter modules included in the core library (`NET`, `KJV` Bibles; `AIC`, `CAIC` Commentaries) that cannot be deleted from Manage Modules.
- **Installed** — Optional module currently installed locally and eligible for removal.
- **Custom** — Module sourced from your configured custom data repository (`data_custom`).

### 2. Library Setup & Updates (`LibrarySetup`)
On first launch or when checking for library updates, a modal progress card displays:
- **Phase status**: Checking Bible data, podcast, Bible audio, agent workspace, or custom data.
- **Live progress bar**: Byte-level progress when downloading an archive (`bytes / size`) or file-count progress (`index / total`).
- **Clear recovery actions**: **Retry** if core Bible data is still missing (e.g., offline first run), or **Continue** once complete or when falling back to existing local data.

### 3. Bookmarks, Highlights & History (`LibraryDialog`)
Open **Bookmarks & History** from the toolbar/menu to jump back to saved passages across three tabs:
- **Bookmarks**: Click any bookmark to open it in the Bible pane, click the trash icon to remove one, or **Clear All**.
- **Highlights**: Filter saved verse highlights by **All** or any highlight color category, click to jump to the verse, or delete individual highlights.
- **History**: Browse recent reading history entries and click any item to reopen it, or **Clear All**.

### UI Differences Across Platforms
- **Desktop**: Downloads extract directly into `~/accordbible/data/` (and `~/accordbible/data_custom/` for custom modules) with live disk-space reporting.
- **Web**: Server operators manage the shared data directory on the server; Bookmarks, Highlights, and History work seamlessly per user settings.
- **Mobile**: Dialogs cap width to `min(94vw, 560px)` and height to `min(82vh, 620px)` for clean mobile presentation.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **Modules UI** | `frontend/src/components/common/ManageModulesDialog.vue` | Category toggle (`bibles`/`commentaries`/`books`), filter, Installed toggle, GitHub catalog refresh, install/delete actions |
| **Setup Overlay** | `frontend/src/components/common/LibrarySetup.vue` | Blocking progress dialog during initial download/update with Retry/Continue handling |
| **Bookmarks/History UI** | `frontend/src/components/common/LibraryDialog.vue` | Three-tab modal (`bookmarks`, `highlights`, `history`) backed by `store.settings` |
| **Go Module Engine** | `internal/install/modules.go`, `internal/install/action.go`, `internal/install/setup.go` | Catalog caching, GitHub download/extraction, starter-module protection, custom repo support, per-module mutex locking |
| **Tests** | `internal/install/modules_test.go`, `internal/install/install_test.go`, `internal/install/delete_audio_test.go` | Module classification, install, and deletion tests |

### Go RPC Methods (`callGo<T>(...)`)
- `ListInstallableModules(category, refresh)` → `ModuleInfo[]` (`{ category, name, targetRel, zipRel, sizeBytes, installed, core?, custom? }`)
- `InstallDataModule(category, name, custom)` → installed path (calls `store.rescanResources()` after success)
- `DeleteDataModule(category, name, custom)` → freed byte count (`int64`) (calls `store.rescanResources()` after success)

### Core Starter Module Rules (`internal/install/modules.go`)
- `isStarterBible(name)`: `NET`, `KJV`
- `isStarterCommentary(name)`: `AIC`, `CAIC`
- Core starter modules are marked `core: true` (`optional: false`) and cannot be deleted via `ManageModulesDialog`.

### Store State (`LibraryDialog`)
- `store.libraryDialogOpen` — Dialog visibility flag.
- `store.settings.bookmarks` — Saved bookmarks (`removeBookmark(idx)`, `clearBookmarks()`).
- `store.settings.verse_highlights` — `Record<string, string>` keyed by `b.c.v` (`setVerseHighlight(b, c, v, '')`).
- `store.settings.reading_history` — Recent passage history (`clearHistory()`).
- `store.highlightPalette` — Color swatches & labels used for highlight filtering.

### Edge Cases & Maintenance Notes
- **Concurrent installs**: `internal/install/modules.go` uses a per-module mutex map (`modInstallLock`) keyed by module to prevent overlapping downloads or deletes.
- **Offline detection**: `LibrarySetup.vue` inspects error strings for network failures (`dial tcp`, `no such host`, `network is unreachable`, `connection refused`, `timeout`, `deadline exceeded`, `eof`, `tls`, `offline`) to display a friendly message.
- **Catalog caching**: `ListInstallableModules('', false)` reads the cached catalog; clicking **Refresh** passes `refresh = true` to query GitHub.
