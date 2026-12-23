# Chapter Summary (`Summary`)

The **Chapter Summary** tool delivers concise, AI-generated chapter overviews for any chapter in the Bible, with conversational filler stripped and clean Markdown formatting.

---

## User Guide

### What It Does
- Summarizes a chapter's key events, arguments, and turning points in seconds.
- Provides clickable verse references and book titles directly inside the summary.
- Syncs with the active Bible chapter when stepping forward or backward.

### Step-by-Step Usage
1. **Open Chapter Summary**: Choose **Chapter Summary** from the Left Drawer, Tool Tab `+` menu, the Bible pane's **Chapter menu**, or **Chapter Indexes → Chapter Tools**.
2. **Navigate Chapters**:
   - Type a chapter reference (e.g. `John 3` or `Psalm 23`) in the reference box and press `Enter` or click **Search**.
   - Use the **Previous (`chevron_left`)** and **Next (`chevron_right`)** buttons to step chapter by chapter.
3. **Follow Links**: Click any embedded Scripture reference to jump to that verse in the Bible pane.
4. **Copy & Export**:
   - **Copy (`content_copy`)**: Copies the raw Markdown summary source (`summarySource`).
   - **DOCX (`description`)** / **TXT (`download`)**: Exports the summary as `Summary_<Book>_<Chapter>`.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or inside a **Multi-Tool** workspace pane; exports open a native save dialog.
- **Web**: Uses the exact same `ReferenceToolsView.vue` UI; exports trigger a browser download.
- **Mobile**: Compact toolbar with `enterkeyhint="go"` on the reference input and full-width scrollable Markdown rendering (`bm-study-html`); toolbar hides in minimal mode (`.bm-minimal-hide`).

---

## Developer Reference

### Frontend Architecture
- **Component**: [ReferenceToolsView.vue](file:///Users/admin/dev/web/frontend/src/components/tools/ReferenceToolsView.vue) (branch `tab.title === 'Summary'`)
- **Props**: `{ tab: TabItem }` (`tab.b`, `tab.c`, `tab.v`, optional `tab.bible`)
- **Local State**:
  - `passage: Ref<string>` — formatted as `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  - `summarySource: Ref<string>` — raw Markdown returned by Go (used for copy/export)
  - `htmlContent: Ref<string>` — parsed via `marked.parse(text)` unless the response already starts with `<`
- **Navigation Helpers**:
  - `stepStudy(dir)` calls `store.stepPassage(bible, b, c, v, dir, true)` (by chapter) and `store.followFromTool(...)`.
  - `jumpStudy()` resolves input via `CommentaryPassages`, falling back to `FindReferences`.
  - `bibleForPassage()` ensures the chosen Bible actually contains `tab.b` before stepping.

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetChapterSummary(b, c int) string`
  - Selects `chapter_summary.data` (English), `chapter_summary_tc.data`, or `chapter_summary_sc.data` based on `settings.ui_language`.
- `func (a *App) CommentaryPassages(query string) []map[string]int`
- `func (a *App) FindReferences(query string) []map[string]int`
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`
- `func (a *App) ExportDOCX(defaultName, content string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **File path**: `~/accordbible/data/data/chapter_summary.data` (or `_tc.data` / `_sc.data`).
- **SQLite table**: `Summary` — queried with:
  ```sql
  SELECT Content FROM Summary WHERE Book=? AND Chapter=? LIMIT 1
  ```
- **Cleanup & linking**:
  - `cleanChapterSummary(content)` treats `[NO_CONTENT]` as empty, strips AI opening offers (`summaryLeadRes`), and removes follow-up prompts (`aiFollowUpRes`).
  - `rewriteLinkEvents(linkSummaryVerseRefs(linkAIBookTitles(content), b))` converts inline references and book titles into clickable app links.

### Edge Cases & Maintenance
- Missing entries render `No summary available.` cleanly.
- If a dataset stores pre-rendered HTML instead of Markdown, the frontend checks `text.trimStart().startsWith('<')` and skips `marked.parse`.
- To strip new conversational LLM phrases from updated datasets, extend `summaryLeadRes` or `aiFollowUpRes` in `internal/db/tools.go`.
