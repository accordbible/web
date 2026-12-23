# Indexes & Vocabulary (`BookIndex`, `ChapterIndex`, `Indexes`)

The **Index** tools aggregate biblical people, locations, topics, dictionaries, encyclopedia entries, promises, parallels, and original/translation vocabulary for any **Book**, **Chapter**, or **Verse**.

---

## User Guide

### What It Does
Instead of checking five separate reference modules and maps, the three scope levels gather every scholarly link connected to your current passage in one expandable dashboard:
- **Book Indexes (`BookIndex`)**: Whole-book entities, **People Relationship Graph**, **Book Map**, **Book Vocabulary** (original lemmas + translation words with `1x (hapax)` and `2–3x` rarity badges), and **Flashcards**.
- **Chapter Indexes (`ChapterIndex`)**: Chapter-level entities, interactive **Chapter Map** (Leaflet), **People Relationship Graph**, **Promises** & **Parallels**, **Chapter Vocabulary**, **Flashcards**, and **Chapter Tools** quick bar.
- **Verse Indexes (`Indexes`)**: Verse-level entities (`exlbp`, `exlbl`, `exlbt`, `dictionaries`, `encyclopedia`), **Promises** & **Parallels**, and **Verse Tools** quick bar.

### Step-by-Step Usage
1. **Open an Index Tool**: Choose **Book Indexes**, **Chapter Indexes**, or **Verse Indexes** from the Left Drawer, Tool Tab `+` menu, or a passage menu.
2. **Navigate**:
   - Type a book, chapter, or verse reference and press `Enter` or click **Search**.
   - Step backward/forward with **Previous (`chevron_left`)** and **Next (`chevron_right`)**.
3. **Expand Categories (Lazy-Loaded)**: Sections load on demand when opened (in **Verse Indexes**, **Bible Topics** opens automatically). Use the **Type to filter** box in Book/Chapter Indexes to filter across all categories (automatically fetches and expands matching sections).
4. **Explore Interactive Visualizations (Book & Chapter)**:
   - **Map (`map` header or toolbar button)**: Renders a Leaflet map with clickable pins for every location mentioned in the chapter/book. Clicking a pin opens its **Locations** article.
   - **People Relationship Graph (`hub`)**: Renders an interactive `RelationGraph` of characters and their recorded relationships, plus a filter box.
5. **Study Vocabulary & Flashcards (Book & Chapter)**:
   - **Top Lemmas & Rare Words**: Click any original-language lemma chip to open it in **Lexicons**. Rarity badges highlight `1x (hapax)` (deep orange) and `<= 3x` (amber).
   - **Flashcards (`style` button)**: Opens an interactive Hebrew/Greek flashcard dialog with **Pronounce (`volume_up`)**, tap-to-flip gloss reveal, progress bar, **Still Learning**, and **Got It**.
   - **Translation Vocabulary**: Lists key and rare words in your active tagged translation (with **Hide common words** toggle). Click any word to search it in **Verses**.
6. **Copy & Export Study Sheet (Book & Chapter)**: Click **Download** (`download`) to copy or export the full study sheet as **`.txt`**.

### Quick Bars
- **Book Tools** (bottom of `BookIndex`): *Bible Timelines*, all 10 *Book Analysis* sections, *Book Study* (`MultiTool`), *Chapter Indexes*, and *Book Note*.
- **Chapter Tools** (bottom of `ChapterIndex`): *Bible Audio*, *Bible Podcast*, *Chapter Comparison*, *Chapter Summary*, *Chapter Map*, *Chapter Journey*, *Chapter Study* (`MultiTool`), *Verse Indexes*, *Book Indexes*, and *Chapter Note*.
- **Verse Tools** (bottom of `Indexes`): *Bible Audio*, *Cross-references*, *Treasury*, *Commentary*, *Journey*, *Morphology*, *Verse Comparison*, *Verse Deep Dive* (`MultiTool`), *Chapter Indexes*, and *Verse Note*.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or inside a **Multi-Tool** workspace pane; Leaflet map tiles load from `store.mediaBaseURL/maptile/{z}/{x}/{y}.png`.
- **Web**: Identical `ScopeIndexTool.vue` and `ReferenceToolsView.vue` UI; TXT study sheet export downloads in the browser.
- **Mobile**: Collapsible `q-expansion-item` sections, responsive flashcard modal (`min(92vw, 420px)`), and touch-friendly filter/chip controls; toolbars hide in minimal mode (`.bm-minimal-hide`).

---

## Developer Reference

### Frontend Architecture
- **Book & Chapter Indexes**: [ScopeIndexTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/ScopeIndexTool.vue) (`isChapter = computed(() => props.tab.title === 'ChapterIndex')`)
  - Uses Leaflet (`L`) for inline maps and [RelationGraph.vue](file:///Users/admin/dev/web/frontend/src/components/tools/RelationGraph.vue) for people relationships.
  - Uses `isOriginalChapterBible`, `renameBible` (`utils/bibleOptions.ts`), and `isGreekText`, `isHebrewText`, `speakText` (`utils/tts.ts`).
  - Race-condition guard: `indexGeneration` counter + `sectionJobs` dedup map prevent stale writes when switching chapters quickly.
- **Verse Indexes**: [ReferenceToolsView.vue](file:///Users/admin/dev/web/frontend/src/components/tools/ReferenceToolsView.vue) (branch `tab.title === 'Indexes'`)
  - Uses `verseGeneration` counter + `verseJobs` dedup map for lazy section loading (`exlbp`, `exlbl`, `exlbt`, `dictionaries`, `encyclopedia`).
- **Store State (`useAppStore`)**:
  - `currentBible`, `windowBible()`, `mediaBaseURL`, `settings.search_mode` (when `2`, English translation word searches wrap in `\b...\b`), `booksData.abbrev`.

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetScopeIndexSection(book, chapter int, section string) []db.StudyChip` (`chapter == 0` for whole book)
- `func (a *App) GetScopeVocabulary(book, chapter int, bible string) db.ScopeVocabulary`
- `func (a *App) GetScopePeopleGraph(book, chapter int) db.ScopePeopleGraph`
- `func (a *App) GetChapterCollections(b, c int) map[string][]db.CollectionTopic`
- `func (a *App) GetVerseIndexSection(b, c, v int, section string) []db.StudyChip`
- `func (a *App) GetVerseCollections(b, c, v int) map[string][]db.CollectionTopic`
- `func (a *App) GetLocationPoints(paths []string) []db.LocationPin`
- `func (a *App) CommentaryPassages(query string) []map[string]int` / `FindReferences(query string) []map[string]int`
- `func (a *App) ExportTXT(defaultName, content string) (string, error)`

### Backend & Data Layer
- **Index chips** ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go)): `~/accordbible/data/indexes2.sqlite` (language-resolved table via `scopeIndexTable(lang, section)`). Encyclopedia chips encode IDs as `<module>:::<topic>`.
- **Collections** ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go)): `~/accordbible/data/collections3.sqlite` — tables `PROMISES_INDEXES` and `PARALLEL_INDEXES` (`Tool`, `Number`, `Topic`, `Passages`).
- **People graph**: `~/accordbible/data/data/biblePeople.data`.
- **Vocabulary** ([vocabulary.go](file:///Users/admin/dev/web/internal/db/vocabulary.go)):
  - Original-language lemmas from `morphology.sqlite` (or `morphologyLXX.sqlite` with `source = "main" | "alternate"` for LXX Bibles). Top limit: `15` per chapter, `20` per book. Rare words: `HAVING COUNT(*) <= 3` across the entire Bible.
  - Translation vocabulary from `tagged_translations.sqlite` (table `morphology`, dynamically selecting the active Bible column or falling back to `NET` / `CUV` / `CUVs`). Stopwords are filtered via `commonStopwords` (English & Chinese). Original-language Bibles (`AHGB*`, `OHGB*`, `ORB/OLB/OPB/OIB/ODB`, `LXX*`, `ARLXX*`) skip translation vocabulary.

### Caching, Edge Cases & Maintenance
- All index, graph, and vocabulary panels are lazy-loaded per accordion expansion; `copySheet` / `exportSheet` call `ensureStudyLists()` to load everything first.
- `onActivated` calls `placeMap?.invalidateSize()` so Leaflet renders correctly after switching tabs.
- `onUnmounted` calls `clearPlaceMap()` to prevent map memory leaks.
- To add a new index category, add it to `indexKeys` / `groups` in `ScopeIndexTool.vue`, `verseIndexSections` in `ReferenceToolsView.vue`, and `scopeIndexTable` in `internal/db/tools.go`.
