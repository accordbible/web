# Notes, Notepad & Google Drive Sync

**AccordBible** takes a **local-first** approach to your personal study notes: every note is stored as a standard **Markdown (`.md`)** file on your device (`Documents/biblemate/notes/` on Android, **On My iPhone / iPad → AccordBible → notes/** in the Apple **Files** app on iOS, or your browser's **`IndexedDB`** (`accordbible_notes_v1`) on **AccordBible Web**), with optional two-way Google Drive sync and backup archive export/import.

> **Using AccordBible Web without Google Drive sync?** Notes are **still fully enabled** — they are saved locally in your browser (`IndexedDB`) even when Google Drive sync is not configured on the server. Because browser notes are tied to that device/browser/origin (and cleared if you clear site data), use **Zip All** / **Import notes archive** for manual backups or enable Google Drive sync for automatic cross-device sync.

---

## User Guide

### What It Does
- **Verse, Chapter & Book Notes (`Notes`)**: Attach Markdown notes directly to a single verse (`<b>_<c>_<v>.md`), an entire chapter (`<b>_<c>_0.md`), or a whole book (`<b>_0_0.md`).
- **Global Notepad & Topic Notes (`Notepad`)**: Maintain a general-purpose scratchpad (`notepad.md`) alongside any number of named topical Markdown files (`topics/<slug>.md`).
- **Live Preview & Scripture Linking**: Toggle between raw Markdown editing and rendered HTML preview where Bible references become clickable links that open in the Bible pane.
- **Instant Search & Filtering**: Filter notes by reference/title or search full text across every verse, chapter, book, notepad, and topic note.
- **Optional Google Drive Sync & Archives**: Synchronize notes two-way via your own Google Drive app folder (`drive.appdata`), export individual notes (`.md` / `.docx`), or export/import full backup archives.

### Step-by-Step Usage

#### 1. Writing Verse, Chapter & Book Notes
1. Open **Notes** (`Notes`, `VerseNote`, `ChapterNote`, or `BookNote`) from the Tool Tab `+` menu, the Bible Selection Bar (**Verse Note**), or the Left Drawer.
2. Check the scope label in the toolbar (**Book**, **Chapter**, or **Verse**) and optionally type a verse reference into the top input box and press **Enter** to jump to another note.
3. Type your Markdown note in the editor pane and click **Save** (or press **`Ctrl+S`** / **`Cmd+S`**).
4. Click the **eye icon** (`visibility` / `edit`) to toggle between **Read** (rendered Markdown with clickable verse links) and **Edit** mode.
5. Click the **list icon** (`list`) to open the slide-over **Notes Index** drawer, filter by book/verse or body text, and jump straight to any saved note.

#### 2. Using the Global Notepad & Topic Notes
1. Open **Notepad** to edit the default persistent scratchpad (`~/accordbible/agentic-workspace/notes/notepad.md`).
2. Click **Add Note** (`note_add`) in the toolbar, enter a filename (e.g., `grace` or `sermon-prep`), and confirm to create a new file under `notes/topics/<name>.md`.
3. Click the **list icon** (`Topics`) to browse, filter, and switch between **Notepad** and all saved topic notes.
4. Click the **trash icon** (`delete`) to delete a topic note (the default `notepad.md` uses **Clear notepad** inside the overflow menu instead of delete).

#### 3. Exporting, Importing & Sharing
Open the **download icon** menu (`Save as`) in the toolbar for:
- **Save as** — Download the current note as a `.md` file.
- **DOCX** — Export the current note as a Microsoft Word `.docx` document.
- **Import** — Load a `.md` or `.txt` file into the active note and save immediately.
- **Zip All** — Package all notes (including any `conflicts/*.md` copies) into a standard `.zip` archive (`accordbible_notes.zip` on Web; `notes.zip` on Desktop/Mobile) that is interchangeable across all three platforms.
- **Import notes archive** — Restore or merge notes from a `.zip`, `.json`, or `.md` archive (automatically skipping `conflicts/*.md`).
- **Rebuild Index** — Re-scan the local notes directory and refresh the index drawer & note markers.
- **Clear notepad** — *(Only on default `notepad.md`)* Clear the scratchpad text after confirmation.
- **Share** — Share the note text using the platform share sheet / clipboard helper.

#### 4. Connecting Google Drive Two-Way Sync

> **AccordBible Web server operators:** For the web app, credentials are configured once on the server using a **Web application** client ID (`/auth/google/callback`). See the dedicated setup and troubleshooting guide: [Google Drive Notes Sync Setup & Troubleshooting (Web)](../integrations/google_drive_notes_sync.md).

Optionally synchronize your notes across mobile and desktop devices using your own Google Drive OAuth credentials (`drive.appdata` scope):
1. **Create a Google Cloud Project**: Open [Google Cloud Console](https://console.cloud.google.com/), create a project (e.g., `AccordBible Notes`), and enable the **Google Drive API**.
2. **Configure OAuth Consent Screen**: Under **APIs & Services → OAuth consent screen**, choose **External**, enter an app name, and add your Google email under **Test users**.
3. **Create OAuth Credentials**: Under **APIs & Services → Credentials**, click **+ Create Credentials → OAuth client ID** (`Desktop app`, or `Web application` with redirect URI `http://127.0.0.1:33355/auth`), then copy the **Client ID** and **Client secret**.
4. **Connect & Sync**: Open **Settings**, paste **Google client ID** and **Google client secret**, and save. Click the **cloud icon** (`cloud`) in **Notes** or **Notepad** to sign in and sync immediately.

### UI Differences Across Platforms
- **Desktop**: Notes are stored on disk under `~/accordbible/agentic-workspace/notes/`. Exports open the native OS Save/Export path and Google Drive sync uses `internal/notes/drive.go` + local OAuth loopback callback.
- **Web**: Notes are stored client-side in browser `IndexedDB` (`accordbible_notes_v1`) with zero server-side note storage, using the exact same canonical paths (`<b>_<c>_<v>.md`, `notepad.md`, `topics/<slug>.md`, `conflicts/<id>-<ts>.md`), `.zip` export/import (`frontend/src/utils/notesZip.ts`), Google Drive JSON wire format, and automatic sync triggers (on load, 2s after save, every 1 min, and on tab focus) as Desktop and Mobile.
- **Mobile**: Uses the same `NotesTool.vue` UI with a responsive slide-over index drawer (`min(320px, 80%)`) and native OS files (`Documents/biblemate/notes/` on Android; **On My iPhone / iPad → AccordBible → notes/** on iOS). The toolbar hides automatically in minimal reader mode (`bm-minimal-hide`).

### Tips & Shortcuts
- **`Ctrl+S` / `Cmd+S`**: Save the currently open note immediately (also triggers sync notification if Google Drive is connected).
- **Full-text search threshold**: English/ASCII search queries trigger full-text search at 2+ characters; CJK (non-ASCII) queries trigger on 1+ character after a 200 ms debounce.
- **Verse note markers**: Saving or deleting a verse/chapter/book note increments `store.noteRevision`, updating reader note indicators immediately.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/NotesTool.vue` | Unified editor/preview for `Notes` (Verse/Chapter/Book) and `Notepad` (`notepad.md` + `topics/*.md`), index drawer, search, Drive button, export/import menu |
| **Web Local Store** | `frontend/src/bridge/notesIdb.ts`, `frontend/src/utils/notesZip.ts` | Browser `IndexedDB` (`accordbible_notes_v1`, object store `notes`) interceptor for all note/sync RPCs, auto-sync loop, 3-way hash baseline (`accordbible_notes_sync_state_v1`), and client-side `.zip` export/import |
| **RPC Bridge** | `frontend/src/bridge/wails.ts` | Routes note RPCs through `handleLocalNotesRPC` and initializes `initNotesAutoSync` on load |
| **Go Notes Store** | `internal/notes/notes.go` | Disk-backed `.md` store (`Store`), indexing, topic slug normalization, search (`SearchText`), `.zip`/`.json`/`.md` backup & import |
| **Go Drive Sync** | `internal/notes/drive.go`, `internal/notes/drive_google.go`, `web_session.go` | OAuth 2.0 flow, canonical `drive.appdata` JSON wire format (`<b>_<c>_<v>.json`, `topic_notepad.json`, `topic_<slug>.json`, `bible_index.json`), 3-way hash sync, conflict copies |
| **Tests** | `internal/notes/backup_test.go`, `internal/notes/drive_test.go`, `web_session_sync_test.go` | Backup archive, Desktop/Mobile sync, and Web cross-platform sync unit tests |

### State, Events & Storage Keys
- **Props**: `tab: TabItem` (`tab.title === 'Notepad'` selects Notepad/Topics mode; otherwise Verse/Chapter/Book mode using `tab.b`, `tab.c`, `tab.v`).
- **Store state**: `store.noteRevision` (incremented on save/delete/import/sync to refresh markers and linked editors).
- **Go events (`onGoEvent`)**: `notes-sync` (sync report `{ uploaded, downloaded, removed, conflicts, error? }`) and `notes-updated` (local/remote disk or IndexedDB updates).
- **Web IndexedDB & localStorage**: Database `accordbible_notes_v1`, version `1`, object store `notes` keyed by canonical `path` (`<b>_<c>_<v>.md`, `notepad.md`, `topics/<slug>.md`, `conflicts/<id>-<YYYYMMDD-HHMMSS>.md`), record shape `{ path, content, updated_at }`. Sync baseline persisted in `localStorage` key `accordbible_notes_sync_state_v1`. Legacy `v_*`/`c_*`/`b_*` records are auto-migrated on load/sync.
- **Desktop Disk Layout**: `~/accordbible/agentic-workspace/notes/<b>_<c>_<v>.md`, `<b>_<c>_0.md`, `<b>_0_0.md`, `notepad.md`, `topics/<slug>.md`, `conflicts/<id>-<YYYYMMDD-HHMMSS>.md`.

### Go RPC Methods (`callGo<T>(...)`)
- **Verse/Chapter/Book**: `GetNote(b, c, v)`, `SaveNote(b, c, v, content)`, `GetVerseNote`, `SaveVerseNote`, `GetChapterNote`, `SaveChapterNote`, `GetBookNote`, `SaveBookNote`, `GetChapterNotesVerses(b, c)`, `HasBookNote(b)`, `ListAllNotes()`, `SearchNotes(query)`, `LinkNoteHTML(html)`
- **Notepad & Topics**: `GetNotepad()`, `SaveNotepad(content)`, `ListTopicNotes()`, `GetTopicNote(name)`, `ReadTopicNote(name)`, `SaveTopicNote(name, content)`, `CreateTopicNote(name)`, `RenameTopicNote(old, new)`, `DeleteTopicNote(name)`
- **Sync & Backups**: `NotesSyncStatus()`, `GetGoogleDriveStatus()`, `ConnectGoogleDrive()`, `DisconnectGoogleDrive()`, `SyncNotesNow()`, `ExportNotesZip()`, `ImportNotesArchive()`, `ExportMarkdown(name, content)`, `ExportDOCX(name, content)`

### Web HTTP Endpoints (`web_server.go`)
- `GET /auth/google/status` — Returns `{ configured, connected, redirect_uri }`
- `GET /auth/google/login` — Starts Google OAuth popup flow
- `GET /auth/google/callback` (alias `/auth`) — Completes OAuth callback and notifies opener (`postMessage` type `accordbible-gdrive-connected`)
- `POST /auth/google/logout` — Disconnects Google Drive session and stops auto-sync
- `POST /api/notes/drive/sync` — Exchanges `{ notes, state }` against Google Drive `drive.appdata` using canonical `.json` format and returns `{ uploaded, downloaded, removed, conflicts, updated[], deleted[], conflict_copies[], state, last_sync, error }`

### Edge Cases & Maintenance Notes
- **Cross-platform parity**: Desktop, Mobile, and Web all use the same Drive JSON filenames (`<b>_<c>_<v>.json`, `topic_notepad.json`, `topic_<slug>.json`, `bible_index.json`), 3-way SHA-256 hash diffing, bidirectional delete propagation, and `conflicts/<id>-<YYYYMMDD-HHMMSS>.md` conflict copies.
- **Empty content deletes**: Both `internal/notes/notes.go` and `notesIdb.ts` delete the underlying record/file when saved content is empty (`''`).
- **Conflict safety**: `NotesTool.vue` only auto-reloads from `notes-sync` / `notes-updated` events when `content.value === loaded.value` so unsaved edits in the textarea are never overwritten.
- **Markdown preview debouncing**: `renderPreview()` debounces `marked.parse()` + `LinkNoteHTML` by 150 ms to keep typing smooth on large notes.
