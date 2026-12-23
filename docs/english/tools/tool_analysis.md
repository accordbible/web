# Book Analysis (`Analysis`)

**Book Analysis** provides structured, whole-book scholarly introductions for all 66 books of the Bible, organized into 10 expandable sections.

---

## User Guide

### What It Does
Gives you the literary structure, historical background, theological themes, canonical placement, and practical applications of any biblical book so you can interpret individual chapters in light of the whole book.

### The 10 Structured Sections
1. **Overview** (`info`)
2. **Structural Outline** (`account_tree`)
3. **Logical Flow** (`low_priority`)
4. **Historical Setting** (`history_edu`)
5. **Themes** (`style`)
6. **Keywords** (`vpn_key`)
7. **Theology** (`auto_stories`)
8. **Canonical Placement** (`format_list_numbered`)
9. **Practical Living** (`volunteer_activism`)
10. **Summary** (`summarize`)

### Step-by-Step Usage
1. **Open Book Analysis**: Choose **Book Analysis** from the Left Drawer, Tool Tab `+` menu, the Bible toolbar's **Book menu**, or **Book Indexes → Book Tools** (clicking a section button in Book Indexes jumps straight to that section).
2. **Switch Books**: Use the searchable book dropdown in the toolbar (supports localized names and abbreviations via `bookMatches`).
3. **Expand Sections**: Only the targeted section (or **Overview** by default) opens initially; click any section header to expand or collapse it.
4. **Follow Links**: Click embedded verse references or book titles inside any section to jump straight to that passage in the Bible pane.
5. **Copy & Export**:
   - **Copy (`content_copy`)**: Copies all sections as clean Markdown (`# <Book>` + `## <Section>` headings).
   - **DOCX (`description`)** / **TXT (`download`)**: Exports the entire analysis cleanly.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or in a **Multi-Tool** workspace pane; exports open a native save dialog.
- **Web**: Identical `ReferenceToolsView.vue` layout; exports trigger a browser file download.
- **Mobile**: Single-row compact toolbar with searchable book picker and collapsible `q-expansion-item` sections suited for narrow screens; toolbar hides in minimal mode (`.bm-minimal-hide`).

---

## Developer Reference

### Frontend Architecture
- **Component**: [ReferenceToolsView.vue](file:///Users/admin/dev/web/frontend/src/components/tools/ReferenceToolsView.vue) (branch `tab.title === 'Analysis'`)
- **Props**: `{ tab: TabItem }` (`tab.b`, optional `tab.query` matching a section label such as `'Themes'` or `'Structural Outline'`)
- **Local State**:
  - `analysisParts: Ref<string[]>` — HTML/Markdown sections returned by Go
  - `sectionOpen: Ref<boolean[]>` — tracks open state per expansion item
  - `analysisSections` — ordered metadata array of `{ label, icon }`
  - `filteredBibleBooks` — book selector options filtered by `bookMatches(store.booksData.abbrev, book.value, val)`
- **Store State (`useAppStore`)**:
  - `booksData.abbrev`, `store.bookName(b, true)`, `store.settings.dark_mode`, `store.t(...)`
- **Section deep-linking**: `focusAnalysis()` performs a case-insensitive match of `props.tab.query` against `analysisSections[i].label` and opens that section (falling back to index `0`).

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetBookAnalysis(b int) []string`
  - Selects `book_analysis.data` (English), `book_analysis_tc.data`, or `book_analysis_sc.data` based on `settings.ui_language`.
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **File path**: `~/accordbible/data/data/book_analysis.data` (or `_tc.data` / `_sc.data`).
- **SQLite table**: `Introduction` — queried with:
  ```sql
  SELECT Content FROM Introduction WHERE Book=? ORDER BY Section
  ```
- **Post-processing**:
  - Skips stand-in placeholder rows (`analysisPlaceholder(c)`), preventing section-index drift in Chinese NT books.
  - Formats content with `prepareAnalysisSection(c)`.
  - Links book titles and verse references using `rewriteLinkEvents(linkSummaryVerseRefs(linkAIBookTitles(section), b))`.

### Edge Cases & Maintenance
- If `analysisParts` is empty, the UI renders `No book analysis available.`
- Because `sectionOpen` aligns positionally with `analysisSections`, any change to section ordering in the `.data` file must be mirrored in `analysisSections` inside `ReferenceToolsView.vue` (and `bookSections` inside `ScopeIndexTool.vue`).
- Export (`analysisMarkdown`) strips HTML via a temporary DOM element and preserves section labels in the active UI language.
