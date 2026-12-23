# Bible Commentary (`Commentary`)

The **Commentary** tool gives you instant, offline access to **30+ classic theological and exegetical commentaries**, **AI Commentaries** in English, Traditional Chinese, and Simplified Chinese (`AIC`, `AICTC`, `AICSC`), and any custom `.commentary` modules placed in `~/accordbible/data_custom/`.

---

## User Guide

### What It Does
- Displays verse, range, multi-passage, or whole-chapter commentary notes alongside your Bible text.
- Renders AI Commentary modules (`AIC`, `AICTC`, `AICSC`) from Markdown while preserving classic HTML commentaries verbatim.
- Repairs legacy citation quirks, resolves internal footnote anchors (for example in *Calvin*, *Lange*, and *Expositor's Greek New Testament*), and adapts legacy colors for Dark Mode.
- Automatically downloads a missing commentary module on demand when you request one that is not yet on disk.

### Step-by-Step Usage
1. **Open Commentary**: Select **Commentary** from the Left Drawer, a Tool Tab `+` menu, a verse's **Context Menu**, or **Verse Indexes → Verse Tools**.
2. **Select a Commentary**:
   - Use the searchable module dropdown at the top-left (type a code like `KD` or title like `Meyer` to filter).
   - Or click a chip in the **Favorites Bar** (up to 6 chips shown; defaults to your localized AI Commentary, `CBSC`, and `BI`).
3. **Enter a Reference**: Type a single verse (`John 3:16`), range (`Romans 8:1-17`), multiple passages (`John 3:16; Rom 5:8`), or a whole chapter (`John 3`), then press `Enter` or click **Search**.
4. **Direct Module Syntax**: Type `barnes:::John 3:16` in the reference box (or **Quick Search**) to switch to that module and load the passage in one step.

### UI Controls & Tips
- **Favorites Bar Chips**: One-click switching between pinned commentaries; selecting a module persists it to `settings.favorite_commentary`.
- **Book Autocomplete**: Focusing the reference box displays localized book-name suggestions as you type.
- **History (`history` button / `Arrow Up`)**: Press `Arrow Up` in an empty input box or click the history icon to restore your last query.
- **Clickable Citations & Footnotes**: Scripture links open in the Bible pane without closing the commentary. Self-dictionary links (`dict://SELF.*`) are rewritten to sibling `TBESG` / `BDB` lexicons when installed.
- **Copy & Export (`download` menu)**: Copy formatted plain text to the clipboard or export as **`.txt`** or **`.docx`** with `# <passage> (<module>)` as the title.
- **Minimal Mode**: The toolbar hides under `.bm-minimal-hide` for distraction-free reading.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or inside a **Multi-Tool** pane; native file-save dialog is used for `.txt` / `.docx` exports.
- **Web**: Shares the exact same `CommentaryTool.vue` UI; exports trigger a browser file download, and module access runs against the server's data directory.
- **Mobile**: Compact toolbar with `enterkeyhint="search"` on the reference input, touch-friendly favorite chips, and scrollable reading area (`q-scroll-area`).

---

## Included Classic & AI Commentaries

`AIC` · `AICTC` · `AICSC` · `Barnes` · `Benson` · `BI` · `Brooks` · `Calvin` · `Clarke` · `CBSC` · `CECNT` · `CGrk` · `CHP` · `CPBST` · `EBC` · `ECER` · `EGNT` · `GCT` · `Gill` · `Henry` · `HH` · `ICCNT` · `JFB` · `KD` · `Lange` · `MacL` · `PHC` · `Pulpit` · `Rob` · `Spur` · `Vincent` · `Wesley` · `Whedon`

---

## Developer Reference

### Frontend Architecture
- **Component**: [CommentaryTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/CommentaryTool.vue)
- **Props**: `{ tab: TabItem }` (`tab.b`, `tab.c`, `tab.v`, `tab.query`)
- **Utilities / Dependencies**:
  - `marked` (parses Markdown for `aiModules = new Set(['AIC', 'AICTC', 'AICSC'])`, split on `<hr>` so multi-verse sections render independently)
  - `bookNameSuggestions` from `frontend/src/utils/bookSuggest.ts`
  - `callGo` bridge from `frontend/src/bridge/wails.ts`
- **Store State (`useAppStore`)**:
  - `resources.commentaries` (`string[]`), `resources.commentary_names` (`Record<string, string>`)
  - `settings.favorite_commentary` (single active default), `settings.favorite_commentaries` (favorites bar list)
  - `settings.ui_language` (`'en' | 'tc' | 'sc'` — selects `AIC`, `AICTC`, or `AICSC`)
  - `settings.dark_mode` (re-triggers `load()` so Go applies `db.ApplyStudyDark`)
  - `booksData.abbrev`

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) CommentaryPassages(query string) []map[string]int`
  - Uses `parser.NewVerseParser(lang).CommentaryTargets(query)` to return `{ b, c, v }` targets.
- `func (a *App) GetCommentary(module string, b, c, v int) string`
  - Single-verse wrapper around `commentaryHTML(module, b, c, []int{v})`.
- `func (a *App) GetCommentarySpan(module string, b, c int, verses []int) string`
  - Groups contiguous targets in the same `(b, c)` so notes spanning multiple verses (e.g. *Biblical Illustrator*) are returned only once.
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **File path**: Resolved via `a.cfg.GetCommentaryPath(module, a.cfg.IsCustomAuthorized())` from `commentaries/` or `data_custom/`.
- **SQLite table**: `Commentary` — supports two schemas detected dynamically via `tableColumns(conn, "Commentary")`:
  1. Chapter-blob schema: `(Book, Chapter, Scripture)` — split on `<hr>` and filtered by `id="v<b>.<c>.<v>"` markers (`commentarySectionsForVerses`).
  2. Verse-row schema: `(Book, Chapter, Verse, Content)` — queried directly by `(Book, Chapter, Verse)` or all verses when `v == 0`.
- **On-demand install**: If `dbPath == ""` and `module` is non-empty, `commentaryHTML` attempts `a.InstallDataModule("commentaries", module, false)`.

### Caching, Normalization & Edge Cases
- **Footnote preservation**: `commentaryHashTargets` and `commentaryHasAnchor` keep `<a href="#id">` target sections in the same chapter so *Calvin*, *Lange*, and *EGT* footnotes remain visible even when stored after `<hr>`.
- **Greek headword cache**: `greekHeadCache` (mutex-protected) caches `TBESG` `Lexicon` headwords folded via Unicode NFD normalization for rewriting `dict://SELF.*` links.
- **Hebrew Psalm numbering**: `hebrewPsalmCommentary` enables `vp.HebrewPsalms = true` for `KD`, `Lange`, and `Pulpit`.
- **AI cleanup**: `aiLeadRe` and `aiFollowUpRes` strip conversational opening/closing boilerplate from `AIC` / `AICTC` / `AICSC`.
- **Legacy link repair**: `repairZachariahStoredLinks`, `repairNamedVerseLinks`, `repairPsalmsOfSolomonStored`, `repairIbidLinks`, `repairGospelAbbreviation`, `repairClassicalLoci`, `repairJosephusLoci`, `repairVolumeLoci`, `repairJudeVerses`, and `repairUninstalledBookCites` fix broken citations in older commentaries.

### Extending / Maintaining
- To add display titles for a new commentary code, update `commentaryTitles` in `CommentaryTool.vue` (or supply it in `resources.commentary_names` from the library manifest).
- To add another commentary using Hebrew Psalm numbering, add its base code to `hebrewPsalmCommentary` in `internal/db/tools.go`.
- To support a new AI commentary module code, add it to `aiModules` in `CommentaryTool.vue` and to the `base == "AIC" || ...` branch in `prepareVerseCommentary`.
