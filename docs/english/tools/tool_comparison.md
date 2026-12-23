# Chapter & Verse Comparison (`CompareChapter`, `VerseComparison`)

Compare multiple Bible translations simultaneously with automatic **English and Chinese word-level diff highlighting**, sticky headers, optional **Septuagint word mapping**, and **TXT / DOCX / XLSX** exports.

---

## User Guide

### Chapter Comparison (`CompareChapter`)
1. **Open Chapter Comparison**: Choose **Chapter Comparison** from the Left Drawer, Tool Tab `+` menu, or **Chapter Indexes → Chapter Tools**. (Can also open in the Bible Area when `compare_chapter_in_bible_area` is enabled in Settings.)
2. **Navigate Chapters**: Use the searchable book dropdown, chapter dropdown, or **Prev / Next Chapter** buttons (also repeated at the bottom of the chapter).
3. **Choose Translations**: Add or remove translation chips in the second toolbar row (`q-select multiple use-chips`). Custom sets persist in `settings.chapter_comparison_bibles`.
4. **Switch Display Mode**:
   - **Verse-by-Verse** (`compare_chapter_verse_by_verse`): Table layout with a sticky `#` verse column, sticky translation headers, and row hover highlight. Click any verse number to jump to that verse in the Bible pane.
   - **Side-by-Side**: Parallel full-chapter columns (`min-width: 320px` each) scrolling together horizontally.
5. **Toggle Diff Highlighting**: When **Verse-by-Verse** is active, toggle **Diff** (`compare_chapter_diff`) to highlight words that differ from the first (primary) selected translation using `bm-diff`.
6. **Reverse Interlinear & LXX Mapped Words**: When `lxx_show_mapped_words` or `reverse_interlinear` is enabled in Settings, words are decorated automatically after each load (Hebrew/OT chapters `1–39` fetch LXX pairs using `lxx_pair_min_conf`).
7. **Export**: Click **TXT (`download`)**, **DOCX (`description`)**, or **XLSX (`table_chart`)** to export either a verse-by-verse table or side-by-side column view.

### Verse Comparison (`VerseComparison`)
- Compares a single verse across multiple translations (defaulting to `settings.verse_comparison_mode` / `settings.verse_comparison_bibles`).
- Accessible from the Left Drawer, Tool Tab `+` menu, **Quick Search**, **Cross-References** card menus, **Verse Indexes → Verse Tools**, and any verse's **Context Menu**.
- In the frontend, `VerseComparison` routes directly to the **Verses** view (`VerseSearchView.vue`) with a `<v1>,<v2>,...:::<ref>` query string, including word-diff highlighting and LXX/Hebrew word pairing when comparing Hebrew and Septuagint editions.
- **Septuagint pairing**: How close a Hebrew–Greek pair must be is controlled by **Septuagint pairing** (`lxx_pair_min_conf`, default `50`) in Settings; `-a` editions use the alternate Septuagint map.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Full multi-column horizontal scroll table with sticky verse numbers and headers; exports open a native save dialog.
- **Web**: Identical `CompareChapterTool.vue` UI; exports trigger a browser download.
- **Mobile**: Compact two-row scrollable toolbar (`.bm-compare-toolbar`, hidden in minimal mode via `.bm-minimal-hide`), horizontally scrollable translation chip bar and table (`overflow: auto`), and bottom chapter-step buttons.

---

## Developer Reference

### Frontend Architecture
- **Chapter Comparison Component**: [CompareChapterTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/CompareChapterTool.vue)
  - Props: `{ tab: TabItem }` (`tab.b`, `tab.c`, `tab.v`, optional `tab.bible`, optional `tab.query` comma-separated translation codes).
  - Utilities: `wordDiff` (`utils/wordDiff.ts`), `bookListLabel`, `bookMatches`, `chapterComparisonBibles`, `labeledBibleOptions`, `optionCode`, `renameBible` (`utils/bibleOptions.ts`).
  - Composables: `decorateLXXWords`, `decorateReverseInterlinear`, `lxxMinConf`, `setLXXPairs` from `frontend/src/composables/lxxHighlight.ts`.
  - Exports generate Markdown tables for `ExportDOCX`, row/column arrays for `ExportXLSX`, and sectioned plain text for `ExportTXT`.
- **Verse Comparison Routing**: Handled in `App.vue`, `utils/toolMenu.ts`, `MultiTool.vue`, `LeftDrawer.vue`, and `QuickSearch.vue` by mapping `'VerseComparison'` → `'Verses'` (`VerseSearchView.vue`).
- **Store State (`useAppStore`)**:
  - `resources.bibles`, `resources.bible_names`, `booksData.abbrev`, `booksData.chapters`
  - `settings.chapter_comparison_mode`, `settings.chapter_comparison_bibles`, `settings.compare_chapter_verse_by_verse`, `settings.compare_chapter_diff`
  - `settings.verse_comparison_mode`, `settings.verse_comparison_bibles`, `settings.verse_highlights`, `highlightPalette`, `settings.dark_mode`
  - `settings.lxx_pair_min_conf`, `settings.lxx_show_mapped_words`, `settings.reverse_interlinear`

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetBibleChapterHTML(bible string, b, c int) string` (used in Side-by-Side mode)
- `func (a *App) GetBibleChapterVerses(bible string, b, c int) []db.VerseRow` (used in Verse-by-Verse mode & exports)
- `func (a *App) GetBibleBookList(bible string) []int`
- `func (a *App) GetBibleChapterList(bible string, b int) []int`
- `func (a *App) GetLXXHebrewPairs(book, chapter, minConf int) []db.LXXPair`
- `func (a *App) GetReverseInterlinear(bible string, book, chapter int) []db.RevGloss`
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`
- `func (a *App) ExportXLSX(defaultName string, headers []string, rows [][]string, sheetName string) (string, error)`

### Word-Diff Algorithm ([word_diff.go](file:///Users/admin/dev/web/internal/parser/word_diff.go))
- `parser.WordDiffHTML(base, other string) string` computes an LCS (longest common subsequence) diff in Go, wrapping added/replaced tokens in `<span class="bm-word-diff">...</span>`.
- **CJK + English tokenization** (`diffTokens`): Splits English on whitespace (keeping words whole) and splits Han characters (`U+3400–U+9FFF`, `U+F900–U+FAFF`) individually so Chinese differences like `愛` vs. `爱` highlight only the changed character.
- **Guardrail**: If `len(bw) * len(ow) > 20000`, skips DP and returns escaped `other` to avoid excessive memory/CPU use.
- **Note**: In `CompareChapterTool.vue`, client-side diffing calls `wordDiff(base, raw, (word) => '<span class="bm-diff">' + word + '</span>')` from `frontend/src/utils/wordDiff.ts`.

### Edge Cases & Maintenance
- Opening with a `tab.v >= 1` scrolls the matching verse row (`[data-verse]` or `[id="v<b>.<c>.<v>"]`) into view centered.
- `versionsFromQuery(raw)` ignores `tab.query` values containing `:::` or digits so passage queries are not mistaken for Bible codes.
- `selectedBibles` is de-duplicated and filtered against installed `resources.bibles` via `usable()`.
- Verse highlights (`settings.verse_highlights`) are applied inline in `cellHtml` respecting light/dark palette styles.
