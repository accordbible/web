# Treasury of Scripture Knowledge (`Treasury`)

The **Treasury (TSKe)** tool provides the classic *Treasury of Scripture Knowledge Enhanced*—a phrase-by-phrase cross-reference, keyword, and topical index for verses and chapters across the Bible.

---

## User Guide

### What It Does
Unlike verse-level cross-reference lists, **TSKe** breaks each verse into individual clauses and key phrases, linking each phrase to parallel passages, biblical people, places, and Strong's entries.

### Step-by-Step Usage
1. **Open Treasury**: Select **Treasury** from the Left Drawer, Tool Tab `+` menu, a verse's **Context Menu**, or **Verse Indexes → Verse Tools**.
2. **Enter or Sync a Passage**:
   - Type a verse (`Psalm 23:1`), range (`John 3:16-18`), multiple verses, or an entire chapter (`Romans 8`), then press `Enter` or click **Search**.
   - Updating the linked Bible verse automatically reloads the TSKe entry.
3. **Follow Interactive Links**:
   - Click any Scripture reference to open it in the Bible pane.
   - Click embedded person, place, or Strong's links to open the corresponding dictionary, encyclopedia, or lexicon entry.
4. **Open All Cited References**: Click the **`open_in_new`** button in the action bar (shows the deduplicated reference count) to open every verse cited in the entry inside a **Verses** tab.
5. **Copy & Export**: Use **Copy (`content_copy`)**, **TXT (`download`)**, or **DOCX (`description`)** in the Treasury header bar.

### Tips & Shortcuts
- **`Arrow Up`** / **History icon (`history`)**: Restores your previous query when the input box is empty.
- **Book Autocomplete**: Focusing the reference box displays localized book-name suggestions.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or inside a **Multi-Tool** workspace pane; exports open a native save dialog.
- **Web**: Uses the exact same `CrossReferencesTool.vue` UI in Treasury mode; exports trigger a browser download.
- **Mobile**: Compact toolbar with `enterkeyhint="search"` and scrollable HTML reading area (`q-scroll-area`, `.bm-study-html`).

---

## Developer Reference

### Frontend Architecture
- **Component**: [CrossReferencesTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/CrossReferencesTool.vue) (shared with **Cross-References**; active when `isTreasury = computed(() => props.tab.title === 'Treasury')`)
- **Props**: `{ tab: TabItem; compact?: boolean }`
- **Local State**:
  - `tskeHtml: Ref<string>` — HTML returned by `GetTreasury`
  - `cited: ComputedRef<string[]>` — parses `emitEvent('cr'|'bcv', ...)` and `cr(...)`/`bcv(...)` calls out of `tskeHtml` using `store.crBooks` to map CR book IDs to canonical book numbers, deduplicating ranges and single verses
- **Store State (`useAppStore`)**:
  - `crBooks` (loaded from `GetCRBooks`), `settings.dark_mode`, `bookName(book, true)`
- **Action Handlers**:
  - `openCited()` calls `store.openInArea2('Verses', { query: cited.value.join('; '), label: store.t('Treasury verses') }, true)`.
  - `copyTreasury()` / `exportTreasury(fmt)` extract plain text from `tskeHtml` via a temporary DOM element.

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetTreasury(query string) string`
  - Parses `query` via `parser.NewVerseParser(lang).CommentaryTargets(query)`. If `verse == 0` (whole chapter), expands all verses from `1` to `parser.GetVersesCount(b, c)` and joins non-empty entries.
- `func (a *App) GetTSKE(b, c, v int) string`
  - Single-verse helper calling `a.treasuryVerse(b, c, v)`.
- `func (a *App) GetCRBooks() map[string]int`
  - Returns the CR-to-canonical book number mapping from `staticdata.Get().CRBooks`.
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **File path**: `~/accordbible/data/cross-reference.sqlite`
- **SQLite table**: `TSKe` — queried with:
  ```sql
  SELECT Information FROM TSKe WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1
  ```

### Edge Cases & Maintenance
- If no entry exists for the requested verse, the UI displays `No TSKE entry for this verse.`
- `cited` skips any parsed book ID that fails validation (`book < 1`, `chapter < 1`, `verse < 1`, or `name.startsWith('Book ')`), preventing bogus links from being pushed to **Verses**.
- Changing `settings.dark_mode` re-runs `refreshFromTab(false)` so dark-mode styling stays consistent.
