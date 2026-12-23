# Bible Verse Search

Search one or more Bible translations simultaneously using **Literal**, **Regular Expression (Regex)**, or offline **Smart** search modes—plus direct verse reference lookup, morphology queries, distribution charts, word-diff comparison, and multi-format exports.

---

## User Guide

### Overview & Quick Workflows

- **Search from the Reader**: Highlight any word or phrase in the Bible Area or Tool Area, then click **Search** in the Bible header (Bible / OT / NT / current book), **Search Bible** on the floating **Selection Action Bar**, or open **Verses** from the Left Drawer / `+` menu.
- **Search History**: Click the history icon inside the search box to re-run any of the last **20** searches, or clear history. Press **↑ (Up Arrow)** when the input is empty to restore the most recent query.
- **Book Autocomplete**: Typing a book name prefix opens a live suggestion dropdown matched against your UI language.
- **Results Paging**: Results display **100** verses at a time with a **Load more** button showing the next batch size and remaining count.

### Three Search Modes

| Mode | Value | Behavior | Works Offline |
|---|---|---|---|
| **Literal** | `1` | Fast substring matching with smart apostrophe folding (`'`, `’`, `‘`, `ʼ`, `` ` `` treated as equivalent). Optional **Case-sensitive** toggle. | Yes |
| **Regex** | `2` | Full regular expression matching (e.g., `forgiv(e\|es\|en\|ing)`). Optional **Case-sensitive** toggle. | Yes |
| **Smart** | `3` | Ranked **BM25** search with automatic **WordNet** lemma/inflection/synonym expansion (`english.sqlite`), **MOEDict** Traditional/Simplified & synonym expansion (`chinese.sqlite`), and **original-language morphology boost** (`morphology.sqlite`) for Strong's numbers, Hebrew/Greek script, and transliterated terms (e.g., `chesed`, `agape`, `shalom`, `logos`). | Yes |

#### Smart Search Expansion Chips & Exclusions

- When **Smart** mode finds expansions, a chip row appears below the toolbar (e.g., `weep → wept cry tears`).
- Exact query matches highlight in **orange** (`.bm-hit`); expanded lemma/synonym matches highlight softly (`.bm-hit-soft`).
- Click the **`×`** on any expansion chip—or type **`-term`** directly in the query (e.g., `Jesus weep -cry`)—to exclude that expansion and re-run the search.

### Search Scope, Multi-Version & Query Syntax

- **Multiple Translations**: Add or remove version chips in the version selector. When searching multiple versions, each result card shows its version code and enables the **Highlight Differences** (`diffMode`) toggle.
- **Testament & Book Filters**: Switch between **All**, **OT**, and **NT**, or select one or more specific books from the **Select Book** multi-select dropdown (searchable by abbreviation, full name, English, TC, or SC). Your scope selection persists across sessions in `localStorage`.
- **Direct Reference Lookup**: Entering a verse reference or range (e.g., `John 3:16`, `Rom 8:28-30`, or Chinese `約 3:16`) retrieves those verses directly in every mode.
- **Incoming Scope Prefixes (`:::`)**: Queries of the form `<versions/scope>:::<terms>` automatically configure the target versions, scope, and query text:
  - `NET,OT:::grace` — searches `NET` Old Testament for `grace`.
  - `NET,KJV,NT:::faith` — searches both `NET` and `KJV` New Testament.
  - `KJV,John:::light` — searches `KJV` Gospel of John.
  - Legacy aliases (`ORB`, `OHGB`, `OIB`, `OPB`, `ODB`, `OLB`, `BHS5`, `OGNT`) automatically map to their `AHGB*` reader.
- **Morphology Queries**: Queries starting with `[EGHL]<digits>|` (e.g., `H430|noun,%` or `G26|@N-DSF`) search `morphology.sqlite` / `morphologyLXX.sqlite`:
  - `L<digits>|...` automatically selects an installed Septuagint edition (`ARLXX`, `LXX`, etc.) if none is selected.
  - Prefix a parsing code with **`@`** (e.g., `@N-DSF`, `@C+RP.NS`) to match `MorphologyCode` exactly or by prefix.
  - Use SQL LIKE wildcards (`%`, `_`) for parsing descriptions.

### Distribution Charts & In-Results Filtering

- **Summary Line**: Displays `OT`, `NT`, optional `Apocrypha`, total matching `verses`, and total `hits`.
- **Distribution Bar Chart**:
  - Shows hit counts per book—or per chapter when filtered to a single book.
  - Click any bar to drill down (and fetch all matches for that book if the initial result set hit the limit). Click again or press **Reset Filter** (`filter_alt_off`) to clear.
  - Export as a **`.png`** image (`image` button).
- **Morphology Breakdown Chart** (morphology queries only):
  - Displays ranked parsing counts in orange bars. Clicking a bar refines the query to that exact parsing (`<ID>|<morphology>,%`).
  - Export as **`.png`**.
- **In-Results Filter Box**: Live-filters displayed verses client-side (respects `Case-sensitive` and `Regex` mode). Charts update dynamically to reflect filtered results.

### Result Card Actions & Compare Translations

Click any result's **reference chip** (`menu_book`) for actions:

- **Copy** — copies `[BIBLE Ref] plain text`.
- **Open in Bible** — navigates Area 1 to the verse.
- **Open here** / **Open in next tab** / **Open in new tab** — opens the chapter in Area 2.
- **Quote in Agents** — sends the verse text and reference to **AccordBible Agents**.
- **Compare Translations** — opens a dialog comparing up to **6** translations with inline word-diff highlights (`.bm-diff`). For OT verses (`1–39`), it also displays the ordered **Hebrew → Septuagint** word alignment table with glosses.
- **Remove** (`×`) — removes a hit from the current list and decrements book/chapter/hit counters live.

### Exports

From the **Download** (`download`) menu:

- **Displayed verses** — exports the currently filtered list (`visible`).
- **All matches** — re-runs `SearchBibleAll` without the display cap and exports every matching verse.
- Formats: **TXT** (`[Ref] text` or `[Ref BIBLE] text`), **DOCX**, and **XLSX** (pivots into one column per Bible when multiple versions are present).

### Desktop, Web & Mobile Experience

- On **Desktop/Web** (`>= 768px`), both the **Distribution** and **Morphology Breakdown** charts start expanded.
- On **Mobile** (`< 768px`), charts start collapsed to preserve vertical reading space; toggle them on anytime with the **Distribution** / **Morphology Breakdown** buttons. Toolbar rows scroll horizontally cleanly.

---

## Developer Reference

### Key Frontend File

`frontend/src/components/search/VerseSearchView.vue`

- **Persistence keys (`localStorage`)**:
  - `bm_verse_search_scope` — `{ scope: 'all' | 'ot' | 'nt', books: number[] }`.
  - `bm_verse_search_history` — string array capped at 20 entries.
- **Key settings (`store.settings`)**: `search_mode`, `search_case_sensitivity`, `verse_comparison_mode`, `verse_comparison_bibles`, `primary_bible`, `secondary_bible`, `ui_language`, `dark_mode`.
- **Highlighting pipeline (`displayHtml`)**:
  1. If `diffMode` is on and another Bible has the same `b.c.v`, renders `wordDiff(base.content, row.content)`.
  2. Otherwise runs `highlightQuery(row.content, query)`:
     - In Smart mode (`3`), wraps `smartExactTerms` with `.bm-hit` and `smartExpandedTerms` with `.bm-hit.bm-hit-soft`.
     - In Literal (`1`) / Regex (`2`), walks text nodes via `TreeWalker` and wraps matches while skipping existing `<mark>` nodes. Apostrophes expand to `['’‘ʼ`]`.
  3. Runs `highlightTaggedWords(html, row.hits)` to wrap morphology word IDs.
- **Pagination**: `pageSize = 100`, `shownCount` resets whenever `results`, `focused`, `bookFilter`, `chapterFilter`, or `filterText` change.
- **Incoming query parser**: `applyIncomingQuery(raw)` guards against reactive scope loops with `ignoreScopeEvent` and `queueMicrotask`.

### Go Backend RPCs & Core Engines

| RPC / Function | Location | Details |
|---|---|---|
| `SearchBible(query, bibles, books, mode, caseSensitive)` | Backend RPC → `db.SearchBibleContent` | Default cap `versesLimit = 2000`; sets `limit_reached: true` when truncated. Returns `BibleSearchResponse` (`results`, `book_counts`, `chapter_counts`, `hit_counts`, `hit_chapter_counts`, `limit_reached`, `smart_expansions`, `smart_exact_terms`, `smart_expanded_terms`). |
| `SearchBibleAll(query, bibles, books, mode, caseSensitive)` | Backend RPC → `db.SearchBibleContent` | Uncapped (`versesLimit = -1`) for full exports. |
| `GetMorphologyBreakdown(query, books, chapter, edition)` | Backend RPC → `db.MorphologyBreakdownIn` | Returns sorted `MorphCount[]` (`{ morphology, count }`). |
| `CompareVerse(bibles, b, c, v)` | Backend RPC | Returns parallel verse rows (`{ bible, text, html, chapter?, verse? }`). |
| `GetLXXVerseAlign(b, c, v, fromLXX, alternate)` | Backend RPC → `db.LXXVerseAlign` | Returns `LXXAlignRow[]` for OT comparison dialogs. |
| `GetBibleBookList(bible)` | Backend RPC | Populates the searchable book dropdown across all selected Bibles. |
| `ExportTXT` / `ExportDOCX` / `ExportXLSX` | Backend RPC | Writes exported search results to disk. |

### `internal/db/bibles.go` Search Pipeline

1. **Reference extraction**: `parser.NewVerseParser(lang).ExtractAllReferences(...)` runs first. When references are found (including ranges like `Rom 8:28-30`), verses are fetched directly from `dbPaths` and grouped/formatted.
2. **Smart Search (`searchMode == 3`)**: When no references are detected, calls `SearchBibleSmartWithMeta(dbPaths[0], vectorDBPath, userInput, topSimilar, bookFilter)` (default `topSimilar = 20`).
3. **Literal / Regex (`searchMode == 1 || 2`)**: Runs concurrently across `dbPaths` using `sync.WaitGroup` and a channel, merging counts and sorting results by `(Book, Chapter, Verse, Bible)`.
4. **Apostrophe folding**: `literalVersePattern()` uses `LIKE` for normal text, switching to `REGEXP` with `['’‘ʼ`]` whenever any apostrophe variant appears.
5. **1 Esdras normalization**: If `SeptuagintStoresEsdrasA(dp)` is true, `citeStoredEsdras()` rewrites book `77` counts and hits back to book `76`.
6. **Morphology SQL safety**: `morphLikeRe` restricts LIKE arguments to `^[%_,a-zA-Z0-9 \-()‘’“”]+$` and `morphCodeRe` restricts `@CODE` arguments to `^[A-Za-z0-9.+/-]+$`. All values are bound SQL parameters.

### `internal/db/smart_search.go` Mechanics

- **In-memory BM25 index**: `loadSmartBibleIndex()` builds an inverted posting list (`map[string][]smartPosting`) per Bible SQLite file, cached in an LRU cache of max **`smartBibleMax = 3`** Bibles (`ClearSmartSearchCaches()` clears it).
- **Tokenization (`tokenizeSmartText`)**: Lowercases, folds Latin diacritics (`foldLatinDiacritic`), tokenizes alphanumeric Latin words, and emits **unigrams + bigrams** for Han (Chinese) runs.
- **Query expansion (`buildSmartQueryGroups`)**:
  - Drops English stop words (`englishStopWords`) unless the query contains only stop words.
  - Weight hierarchy per term group: exact token **`1.0`**, archaic/morphy/WordNet `morph_exc` lemmas & irregular inflections **`0.85`**, regular inflections **`0.82`**, Chinese TC/SC name & MOEDict variants **`0.90`**, WordNet / MOEDict synonyms **`0.45`** (inflected **`0.40`**).
  - Limits displayed `expansions` per term to top **6** (plus any original-language Strong's/script label).
- **Original-language boost (`lookupOriginalMorphVerses`)**: Maps common transliterated terms (`commonOriginalTerms`: `chesed`→`H2617`, `shalom`→`H7965`, `agape`→`G26`, `logos`→`G3056`, etc.), direct Strong's tokens (`H\d+`, `G\d+`), or Hebrew/Greek script against `morphology.sqlite` (`LIMIT 500`), contributing `idf * 1.15` (minimum `idf = 1.5`).
- **Scoring formula**:
  - Uses standard BM25 (`k1 = 1.5`, `b = 0.75`).
  - Takes the **maximum** weighted score per concept group per verse (prevents synonym inflation).
  - Applies a multi-concept coordination multiplier: `score *= 1.0 + 0.35 * (concepts - 1)`.
  - Tie-breaks canonically by `(Book, Chapter, Verse)`.
- **Exclusions**: Tokens prefixed with `-` are stripped from the positive query and excluded from both BM25 scoring and expansion chips.

### Edge Cases & Gotchas

- **Short queries**: `shortQuery()` skips highlighting for empty queries and single ASCII characters (while still highlighting single CJK characters).
- **Verse references with `:`**: `highlightQuery()` skips regex highlighting when `query` contains `:` in Literal/Smart modes so reference lookups don't highlight colons or numbers.
- **Single-Bible Smart Search**: `SearchBibleContent` runs `SearchBibleSmartWithMeta` against `dbPaths[0]` and then fetches those matched references across all selected `dbPaths`.
- **Distribution drill-down vs. cap**: When `limitReached` is true and a user clicks a book bar whose loaded hits are fewer than `bookCounts[book]`, `ensureBookLoaded()` re-runs `SearchBible` scoped to `[book]` and stores results in `focused` without wiping the global distribution chart.

### Extension Guide

- **Adding a transliterated theological keyword for Smart Search**: Add a `"word": "H####"|"G####"` entry to `commonOriginalTerms` in `internal/db/smart_search.go`.
- **Adding a new search mode**: Add the option to the `searchMode` `<q-select>` in `VerseSearchView.vue`, handle it in `SearchBibleContent()` in `internal/db/bibles.go`, and update `highlightQuery()` if custom chip/mark styling is needed.
- **Adding a new export format**: Extend `exportResults(fmt, allMatches)` and `verseExportText()` / `verseExportTable()` in `VerseSearchView.vue`.
