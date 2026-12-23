# Cross-References (`Xrefs`)

The **Cross-References** tool surfaces related passages across the Old Testament, New Testament, and Apocrypha using **ScrollMapper** data, paired with interactive distribution bar charts and full-verse expansion.

---

## User Guide

### What It Does
- Expands any verse or passage reference into related cross-references rendered in your active Bible translation.
- Displays OT / NT / Apocrypha totals and an interactive **Book & Chapter Distribution** bar chart.
- Lets you filter results live, remove individual cards, compare translations, or quote verses directly into **Agents**.

### Step-by-Step Usage
1. **Open Cross-References**: Select **Cross-references** from the Left Drawer, Tool Tab `+` menu, a verse's **Context Menu**, or **Verse Indexes → Verse Tools**.
2. **Enter or Sync a Reference**: Type a verse or passage (e.g. `John 3:16`) and press `Enter` or click **Search**. The tool also updates automatically when the linked tab's `(b, c, v)` changes.
3. **Explore the Distribution Chart**:
   - Click **Distribution** (`bar_chart`) to toggle the bar chart (shown automatically on wide screens `>= 768px` unless in `compact` mode).
   - Click any book bar to filter to that book (and automatically drill down to its chapters); click a chapter bar to filter to that chapter.
   - Click **Reset Filter** to clear chart filtering.
   - Click the **image** icon to export the chart as a `.png`.
4. **Filter Results**: Use the filter input below the chart to search by reference or verse text (accent/case-folded via `containsFolded`).
5. **Per-Verse Card Menu** (click the reference chip): **Copy**, **Open in Bible** (Area 1), **Open here**, **Open in next tab**, **Open in new tab**, **Compare Translations**, or **Quote in Agents**.
6. **Export (`download` menu)**: Export either **Displayed verses** or **All matches** as **TXT**, **DOCX**, or **XLSX**.

### Tips & Shortcuts
- **`Arrow Up`** / **History icon (`history`)**: Restores your previous query when the input box is empty.
- **Book Autocomplete**: Focusing the reference box shows localized book suggestions.
- **Limit Notice**: When a query exceeds `settings.verses_limit` (default `2000`), a warning toast notifies you. Clicking any bar in the distribution chart automatically loads all remaining citations via `GetXrefsAll`.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Distribution chart defaults open; exports open a native save dialog.
- **Web**: Identical `CrossReferencesTool.vue` UI; chart PNG and TXT/DOCX/XLSX exports download directly in the browser.
- **Mobile**: Distribution chart defaults collapsed on screens `< 768px` to maximize reading space; `enterkeyhint="search"` on the input box and touch-friendly verse cards.

---

## Developer Reference

### Frontend Architecture
- **Component**: [CrossReferencesTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/CrossReferencesTool.vue) (shared with **Treasury**; active when `props.tab.title !== 'Treasury'`)
- **Props**: `{ tab: TabItem; compact?: boolean }`
- **Utilities**:
  - `downloadBarChart` (`frontend/src/utils/chartImage.ts`) — renders and downloads `.png` bar chart
  - `containsFolded` (`frontend/src/utils/textFold.ts`) — case/diacritic-insensitive filtering
  - `bookNameSuggestions` (`frontend/src/utils/bookSuggest.ts`)
  - `renameBible`, `verseComparisonBibles` (`frontend/src/utils/bibleOptions.ts`)
- **Store State (`useAppStore`)**:
  - `currentBible`, `resources.bibles`, `settings.primary_bible`, `settings.verse_comparison_mode`, `settings.verse_comparison_bibles`, `settings.dark_mode`
- **Local State**:
  - `verses: Ref<XrefVerse[]>`, `fullBookCounts`, `fullChapterCounts`, `limited`, `bookFilter`, `chapterFilter`, `filterText`, `showChart`

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetXrefs(bible string, b, c, v int, query string) map[string]any`
  - Returns `{ raw, query, verses, limit_reached, book_counts, chapter_counts }`. Respects `settings.verses_limit` (defaults to `2000`).
- `func (a *App) GetXrefsAll(bible string, b, c, v int, query string) map[string]any`
  - Same payload without truncation; used by `loadEveryCitation()` and **Export → All matches**.
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`
- `func (a *App) ExportXLSX(defaultName string, headers []string, rows [][]string, sheetName string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **File path**: `~/accordbible/data/cross-reference.sqlite`
- **SQLite table**: `ScrollMapper` — queried with:
  ```sql
  SELECT Information FROM ScrollMapper WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1
  ```
- **Verse counting**: `db.CitedVerseCounts(dbPath, groups)` counts only citations actually present in the selected Bible (e.g., excluding verses absent from `NET` like Matthew 23:14) so distribution chart totals match the displayed list.
- **Source marking**: `db.MarkLeadingSources` marks the queried input verse(s) with `source: true` (rendered with a **This verse** chip and excluded from `citedVerses` counts).

### Edge Cases & Maintenance
- If `filterText` is non-empty, `chartUsesFull` turns off so chart bars dynamically reflect the filtered subset instead of `fullBookCounts`.
- Clicking **Remove (`close`)** on a verse card removes it from the local `verses` ref without re-querying.
- To change the default cap on expanded citations, adjust `settings.verses_limit` (or the fallback `2000` in `xrefQuery` in `app.go`).
