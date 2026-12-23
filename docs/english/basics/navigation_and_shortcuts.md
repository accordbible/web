# Navigation, Quick Search & Shortcuts

Efficient navigation lets you jump between passages, run triple-colon (`:::`) tool commands, trigger palette actions with `>`, retrace reading history, share deep links or QR codes, and customize global keyboard shortcuts.

---

## User Guide

### Top Toolbar Controls

| Control | Availability | Action |
|---|---|---|
| **Left Menu Drawer (`menu`)** | All | Opens/closes the Left Drawer (`Ctrl+D` / `Cmd+D`). |
| **Brand Title (`AccordBible`)** | Desktop / Tablet | Opens the **URL & QR Code Share** dialog. |
| **Back (`arrow_back`)** | All | Steps backward in reading history (`Alt+Left`). |
| **Forward (`arrow_forward`)** | Desktop / Tablet | Steps forward in reading history (`Alt+Right`). |
| **Quick Search** | All | Universal reference, tool, search, and command palette bar (`Ctrl+F` / `Cmd+F`). |
| **Bookmarks & History (`bookmarks`)** | All | Opens the Bookmarks & Reading History dialog. |
| **Bible Menu (`menu_book`)** | All | Opens the Bible Selection dialog (`Ctrl+O` / `Cmd+O`). |
| **Chapter Comparison (`compare`)** | Desktop / Tablet | Opens `CompareChapter` in Area 2 (or Area 1 if **Bible Compare** is enabled). |
| **Multi-Tool Workspace (`dashboard`)** | Desktop / Tablet | Opens `MultiTool` (`Ctrl+M` / `Cmd+M`). |
| **Note Markers (`edit_note`)** | Desktop / Tablet | Toggles verse note markers (`settings.notes`). |
| **Favorite Tool** | Desktop / Tablet (and Mobile footer) | Opens your configured `favorite_tool` (default `Xrefs`). |
| **Sync (`sync`)** | Desktop / Tablet | Toggles synchronized scrolling and verse selection between Area 1 and Area 2. |
| **Layout Group (`1` / `Split` / `2`)** | Desktop / Tablet | Switches between Bible Only (`Ctrl+B`), Split (`Ctrl+Y`), and Tool Only (`Ctrl+T`). |
| **Fullscreen (`fullscreen`)** | Desktop / Tablet | Toggles fullscreen mode (`Ctrl+W` / `Cmd+W`). |
| **Settings (`settings`)** | All | Opens the Settings dialog. |

---

### Quick Search Box (`QuickSearch.vue`)

Press `Ctrl+F` / `Cmd+F` to focus and select Quick Search. As you type, autocomplete suggests installed Bibles, book names/abbreviations (in all available UI languages), and `tool:::` commands.

- **`Arrow Up` / `Arrow Down`**: Move through autocomplete suggestions.
- **`Tab`**: Insert the highlighted suggestion with a trailing space.
- **`Enter`**: Run the selected suggestion or parse what you typed. If the box is empty, Quick Search falls back to the currently selected text in the active pane.
- **`Escape`**: Close the suggestion menu.

> [!TIP]
> Full-width Chinese colons (`：`) are automatically converted to ASCII `:` before parsing.

#### Supported Inputs

| Input | Action |
|---|---|
| `John 3:16` or `創 1:1` | Jumps to that verse in Area 1 (calls `FindReferences`). Automatically switches to a Bible containing that book if needed (`bibleForPassage`). |
| `NET` (or any Bible code) | Switches Area 1 to that Bible at the current book/chapter/verse. |
| `Bible:::KJV:::John 3:16` | Opens `KJV` at `John 3:16` in Area 2. |
| `NET:::John 3:16` | Opens `John 3:16` specifically in `NET` in Area 1. |
| `commentary:::John 3:16` | Opens Commentary on `John 3:16` in Area 2. |
| `xrefs:::Rom 8:28` | Opens Cross-references for `Rom 8:28` in Area 2. |
| `analysis:::Romans Themes` | Opens Book Analysis for Romans filtered to the `Themes` section (`Overview`, `Structural Outline`, `Logical Flow`, `Historical Setting`, `Themes`, `Keywords`, `Theology`, `Canonical Placement`, `Practical Living`, `Summary`). |
| `versecomparison:::John 3:16` | Opens multi-version verse comparison using your configured comparison versions. |
| `notes:::John` | Opens the Book Note (`c=0, v=0`) for John. |
| `promises_:::` / `parallels_:::` | Opens the Promises or Parallels outline view. |
| `parousia_zh:::` | Opens Parousia in Chinese (`query: 'zh'`). |
| `multi-word text` | Runs a Verse Search in Area 2 (`Verses`). If triggered from a selected phrase in a Tool Bible tab, searches that Tool tab's Bible. |
| `.shortcuts` or `.keys` | Opens the Keyboard Shortcuts dialog. |
| `.print` or `.share` | Shares/prints the active pane(s) according to the current layout (`1` → `bible`, `3` → `tool`, `2` → `both`). |

---

### Command Palette (`Ctrl+K` / `Cmd+K`)

Press `Ctrl+K` / `Cmd+K` from anywhere (or type `>` in Quick Search) to open the built-in command palette:

| Command | Action |
|---|---|
| `> Dark Mode` | Toggles dark mode, applies theme, and saves settings. |
| `> Focus Mode` | Toggles minimal/focus mode (`store.toggleMinimalMode()`). |
| `> Fullscreen` | Invokes `ToggleFullscreen`. |
| `> Settings` | Opens `SettingsDialog`. |
| `> Study Hub (Highlights & Notes)` | Opens `StudyHub` in Area 2. |
| `> Memory Verses` | Opens `StudyHub` with `query: 'memory'`. |
| `> Study Sessions` | Opens `StudyHub` with `query: 'sessions'`. |
| `> Passage Overview` | Opens `MultiTool` with `query: 'Passage Overview'`. |
| `> Add Verse Note` | Opens/focuses Notes on the current verse. |
| `> AccordBible Agents` | Opens `Agents` in Area 2. |
| `> Keyboard Shortcuts` | Opens `ShortcutsDialog`. |
| `> Rescan Data` | Calls `store.rescanResources()`. |

---

### Bookmarks & Reading History

- **Bookmarks**: Toggle bookmarks from the Verse Context Menu or manage them in the **Bookmarks & History** dialog. The Left Drawer lists the top 10 bookmarks for one-click access.
- **Navigation Stack (`Back` / `Forward`)**: AccordBible records up to **50** navigation spots (`navBack` / `navForward`) across both Area 1 and Area 2 whenever you jump passages, open tools, or switch tabs via actions.
- **Persistent Reading History**: Up to **50** recently visited chapters are stored in `settings.reading_history`.
- **Storage**: On **Web**, bookmarks and history live in browser `localStorage` (`accordbible_web_settings_v1`). On **Desktop**, they live in `~/accordbible/accordbible.json`. On **Mobile**, they live in the app's local settings file.

---

### Share Link & QR Code

Open **Share** by clicking the brand title (Desktop/Tablet) or **Left Drawer → Share → URL & QR Code**.
- Displays both the **Web URL** (`https://<host>/?bbt=...&bb=...&bc=...&bv=...&tool=...&l=...`) and the native **App Deep Link** (`accordbible://?...`).
- Renders a **250×250 QR code** generated locally by the Go backend (`EncodeQR` RPC).
- Includes **Copy web link** and **Copy app link** buttons.

---

### Sharing / Printing

Trigger printing/sharing via:
- **`Ctrl+P` / `Cmd+P`**: Layout `1` prints Area 1 directly; Layout `3` prints Area 2 directly; Layout `2` opens a picker (**Bible Area Only**, **Tool Area Only**, **Bible + Tool Areas**).
- **Left Drawer → Share**: Pick a scope directly.
- **Area 1 / Area 2 `⋮` menu**: **Share Bible Tab** or **Share Tool Tab**.
- **Quick Search**: Type `.print` or `.share`.

Print output automatically strips toolbars/buttons/inputs, converts Dark Mode to light paper, expands scrollable regions, and snapshots charts.

---

### Keyboard Shortcuts

Press `Ctrl+/` / `Cmd+/` (or `?` outside text inputs) to open `ShortcutsDialog`. On Desktop & Web, all **12 global shortcuts** can be customized in **Settings → Keyboard Shortcuts**.

#### Customizable Global Shortcuts (`SHORTCUT_ITEMS`)

| Default Shortcut | Action ID | Label |
|---|---|---|
| `Ctrl+F` / `Cmd+F` | `quickSearch` | Quick search |
| `Ctrl+B` / `Cmd+B` | `layoutBible` | Bible Area Only |
| `Ctrl+Y` / `Cmd+Y` | `layoutBoth` | Bible + Tool Areas |
| `Ctrl+T` / `Cmd+T` | `layoutTool` | Tool Area Only |
| `Ctrl+W` / `Cmd+W` | `fullscreen` | Fullscreen |
| `Ctrl+D` / `Cmd+D` | `drawer` | Left Menu Drawer |
| `Ctrl+O` / `Cmd+O` | `bibleMenu` | Bible Menu |
| `Ctrl+E` / `Cmd+E` | `wordLookup` | Word Lookup (`triggerEnglishLookup`) |
| `Ctrl+M` / `Cmd+M` | `multiTool` | Multi-Tool Workspace |
| `Ctrl+G` / `Cmd+G` | `agents` | AccordBible Agents |
| `Ctrl+P` / `Cmd+P` | `print` | Share / Print |
| `Ctrl+/` / `Cmd+/` | `shortcuts` | Keyboard Shortcuts |

Allowed custom keys match `/^[a-z0-9/.,;\-=[\]\\']$/`. Conflicts with existing bindings are rejected with a warning notification.

#### Fixed Context Shortcuts (`FIXED_SHORTCUT_ITEMS`)

| Shortcut | Context | Action |
|---|---|---|
| `Alt + Left` | Global | Back |
| `Alt + Right` | Global | Forward |
| `?` | Global (outside inputs) | Keyboard Shortcuts |
| `Ctrl+K` / `Cmd+K` | Global | Open Quick Search Command Palette (`> `) |
| `Ctrl+S` / `Cmd+S` | Notes / Notepad / Agents Edit | Save current note |
| `Ctrl+S` / `Cmd+S` | AccordBible Agents Chat | Send prompt |
| `Ctrl+Enter` / `Cmd+Enter` | AccordBible Agents Chat | Send prompt |
| `Arrow Up / Arrow Down` | Agents / Menu | Navigate slash-command suggestions |
| `Tab / Enter` | Agents / Menu | Insert selected slash command |
| `Arrow Up` | Tool Input Boxes | Restore previous search/reference query |

---

## Developer Reference

### Key Files

| File | Responsibility |
|---|---|
| [shortcuts.ts](file:///Users/admin/dev/web/frontend/src/utils/shortcuts.ts) | Defines `ShortcutAction`, `SHORTCUT_ITEMS`, `DEFAULT_SHORTCUTS`, `FIXED_SHORTCUT_ITEMS`, key normalization/formatting helpers, `tooltipWithShortcut()`, and `isEditableTarget()`. |
| [ShortcutsDialog.vue](file:///Users/admin/dev/web/frontend/src/components/common/ShortcutsDialog.vue) | Read-only cheatsheet dialog displaying both `SHORTCUT_ITEMS` (live-bound to `store.settings.shortcuts`) and `FIXED_SHORTCUT_ITEMS`. |
| [QuickSearch.vue](file:///Users/admin/dev/web/frontend/src/components/common/QuickSearch.vue) | Autocomplete bar, `toolTitles` map, `paletteCommands`, `FindReferences` RPC parser, `Ctrl+K` listener, and `.shortcuts`/`.keys`/`.print`/`.share` commands. |
| [App.vue](file:///Users/admin/dev/web/frontend/src/App.vue) | Global `onNavKey` handler (capture phase), `passageLink()` / `webPassageURL()`, `openShare()`, `shareArea()`, and toolbar buttons. |
| [appStore.ts](file:///Users/admin/dev/web/frontend/src/stores/appStore.ts) | Navigation history stack (`navBack`, `navForward`, `navSilent`, `captureNav`, `pushNav`, `restoreNav`, `goBack`, `goForward`), `bookmarks`, and `reading_history`. |

### Shortcut Guards & Conflict Behavior

- `onNavKey` ignores `Ctrl/Cmd+<key>` shortcuts when any `.q-dialog` element is open in the DOM.
- `?` only fires when no `.q-dialog` is open **and** `isEditableTarget(e.target)` is `false` (ignores `input`, `textarea`, `select`, and `contenteditable` elements).
- Custom shortcut bindings are saved in `settings.shortcuts` as `{ [action]: key }` (e.g., `{ "quickSearch": "j" }`).

### Platform Differences

- **macOS (`isMacPlatform()`)**: Displays `⌘` prefix in tooltips and dialogs; uses `e.metaKey`.
- **Windows / Linux / Android**: Displays `Ctrl+` prefix; uses `e.ctrlKey`.
- **Mobile Touch**: Keyboard shortcuts are rarely used on phones; core navigation is provided via the bottom footer bar, Left Drawer, and floating buttons.

### Extending Shortcuts or Palette Commands

1. **New customizable shortcut**: Add the action to `ShortcutAction` and `SHORTCUT_ITEMS` in [shortcuts.ts](file:///Users/admin/dev/web/frontend/src/utils/shortcuts.ts), then handle `if (key === keyFor('yourAction'))` inside `onNavKey` in [App.vue](file:///Users/admin/dev/web/frontend/src/App.vue). It automatically appears in both `ShortcutsDialog.vue` and `SettingsDialog.vue`.
2. **New command palette item**: Append `{ label: '> Your Command', run: () => { ... } }` to `paletteCommands` in [QuickSearch.vue](file:///Users/admin/dev/web/frontend/src/components/common/QuickSearch.vue).
3. **New Quick Search `tool:::` alias**: Add the lowercase keyword mapping to `toolTitles` in [QuickSearch.vue](file:///Users/admin/dev/web/frontend/src/components/common/QuickSearch.vue).
