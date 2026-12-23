# Collections: Promises & Parallels (`Promises`, `Parallels`)

Explore curated thematic collections of **Bible Promises** and **Parallel Passages** (including Gospel harmonies / Synoptic parallels) with both a structured **Outline** view and a searchable **Topics** view, distribution bar charts, side-by-side comparison, word-level difference highlighting, and multi-format exports.

---

## User Guide

### What It Does
- **Two Views**:
  - **Outline**: Expandable book-style chapter outline of the entire collection.
  - **Topics**: Searchable topic directory with full rendered Scripture verses from your active Bible translation.
- **Smart Search**: Matches exact topic keys (`tool.number`), titles (case/accent-folded), and falls back to semantic/meaning similarity search (`Similar articles`) when no exact title match exists.
- **Distribution Chart**: Visualize where a topic's verses appear across books and chapters, click any bar to drill down/filter, and export the chart as an image.
- **Parallels Comparison Modes**: On **Parallels** tabs with 2+ verses, toggle **Highlight Differences** (word-level diff against the first passage) and **Side by Side** (responsive multi-column grid).
- **Rich Actions & Exports**: Filter displayed verses, open any verse in the Bible pane, compare translations, quote in **Agents**, copy to clipboard, or export **Displayed verses** / **All matches** as **TXT**, **DOCX**, or **XLSX**.

### Step-by-Step Usage
1. Open **Promises** or **Parallels** from the **Left Drawer → Search & Reference**, a Tool Tab `+` menu, or **Verse Indexes**.
2. Toggle between **Topics** and **Outline** in the top bar.
3. In **Topics**, search for a topic or key and press **Enter** (or click the **Search** icon). Click the **menu icon** (`menu` / `menu_open`) to show or hide the topic list drawer.
4. Click any topic to load its verses. Use **Filter verses** to narrow the loaded verses by reference or text.
5. Click **Distribution** (`bar_chart`) to inspect the book/chapter breakdown chart; click any bar to filter (and automatically fetch all matches if the initial result was capped). Click **Export image** to save the chart.
6. *(Parallels only)* Toggle **Highlight Differences** to mark textual differences against the first passage, and **Side by Side** to arrange parallel passages in columns.
7. Click any verse reference chip for actions (**Open in Bible**, **Open here**, **Open in next tab**, **Open in new tab**, **Compare Translations**, **Quote in Agents**), or use the toolbar **download** menu to export **Displayed verses** or **All matches** as `TXT`, `DOCX`, or `XLSX`.

### UI Differences Across Platforms
- **Desktop**: Split pane with `280px` topic sidebar alongside the verse list; **Side by Side** parallels expand cleanly across `repeat(auto-fit, minmax(260px, 1fr))`.
- **Web**: Same full interface with browser downloads for chart images and TXT/DOCX/XLSX exports.
- **Mobile**: Selecting a topic on screens narrower than `768px` automatically collapses the topic list drawer so verses get full width.

### Tips
- **Recall last query**: Press **Arrow Up** or click the **history icon** in the search input when empty.
- **Large collections**: If the backend indicates `limit_reached`, clicking a chart bar or choosing **All matches** in the export menu fetches the complete verse set via `GetCollectionVersesAll`.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/CollectionTool.vue` | Unified UI for both `PROMISES` and `PARALLEL` tables, Outline/Topics views, chart drill-down, diff & side-by-side modes, exports |
| **Diff Helper** | `frontend/src/utils/wordDiff.ts` | `wordDiff(base, target, wrap)` highlighting differences with `<mark class="bm-diff">` |
| **Chart Export** | `frontend/src/utils/chartImage.ts` | `downloadBarChart(...)` |
| **Text Folding** | `frontend/src/utils/textFold.ts` | `containsFolded(haystack, needle)` |
| **Go RPCs** | `app.go` | `ListCollectionTopics`, `GetCollectionList`, `GetCollectionVerses`, `GetCollectionVersesAll`, `GetOutlineChapters`, `GetOutlineChapter` |
| **Tests** | `internal/db/collection_test.go`, `internal/db/outline_test.go` | Collection and outline database tests |

### Go RPC Methods (`callGo<T>(...)`)
- `ListCollectionTopics(table, '')` → `Topic[]` (`{ tool, number, topic, key }`)
- `GetCollectionList(table, query)` → `{ entries?, similar?: boolean }`
- `GetCollectionVerses(table, key, bible)` → `{ topic, verses[], limit_reached?, book_counts?, chapter_counts? }`
- `GetCollectionVersesAll(table, key, bible)` → `{ verses[] }`
- `GetOutlineChapters(kind)` / `GetOutlineChapter(kind, id)` (`kind`: `'promises' | 'parallels'`)

### Edge Cases & Maintenance Notes
- **Table mapping**: `tab.title === 'Promises'` maps to table `'PROMISES'` (outline `'promises'`); otherwise `'PARALLEL'` (outline `'parallels'`).
- **Initial view**: Opens in `'topics'` when `props.tab.query` is provided, otherwise `'outline'`.
- **Dark mode outline reload**: Toggling `store.settings.dark_mode` clears cached `outline[].html` strings so chapters re-render with updated colors.
- **Translation switching**: Changing `collectionBible()` automatically reloads the currently active topic in the new translation.
