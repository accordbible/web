# Bible Translations & Reader Features

AccordBible renders standard and tagged Bible translations with clean reading typography while linking every verse number, word, book, and chapter directly into the rest of your study library.

---

## User Guide

### Overview & Study Impact

The Bible reader is designed to keep reading fluid across **Desktop**, **Web**, and **Mobile** viewports without sacrificing instant access to deep study tools:

- **Continuous reading flow** with prose paragraphs, poetry indentation, section headings, and red-letter styling (where supported by the translation).
- **One-click contextual tools** from every verse number, book header, and chapter header—jump straight into commentaries, cross-references, morphology, comparison views, notes, or AccordBible Agents without retyping references.
- **Personal study layer** with local semantic verse highlights, bookmarks, book/chapter/verse Markdown notes, and exports to TXT, DOCX, or XLSX.
- **Side-by-side comparison** with synchronized scrolling across the **Bible Area** (Area 1) and **Tool Area** (Area 2).

### Desktop, Web & Mobile Experience

| Viewport | Navigation & Controls |
|---|---|
| **Desktop / Web** (`>= 768px`) | Compact passage header bar (`Bible · Book C:V`) with Previous/Next chapter arrows and inline icon actions. The **Bible Selection Dialog** opens in the classic **3-column layout** (Books grouped into Old Testament / New Testament / Apocrypha, Chapters, Verses). Tooltips appear on hover (when enabled) or click. |
| **Mobile / Narrow** (`< 768px`) | Touch-friendly **horizontal swipe** inside the chapter view navigates chapters (`next` on swipe left, `prev` on swipe right; ignored when text is actively selected or swipe takes > 600 ms). The floating **Selection Action Bar** shifts up (`bottom: 64px`) to clear bottom navigation bars. **Word tooltips** show a dedicated title header and close (`×`) button. Enable **Simple Bible Menu** (`simple_bible_menu`) in Settings for the step-by-step **3-fold wizard** (Book → Chapter → Verse) inside the Bible Selection Dialog. |

### Reading & Navigating Passages

1. **Passage Selector Bar** (`BibleSelector`):
   - Shows the current version, abbreviated book, chapter, and verse (e.g., `NET · Gen 1:1`).
   - Use the **Previous Chapter** (`chevron_left`) and **Next Chapter** (`chevron_right`) arrows on either side of the passage button, or the **Prev Chapter / Next Chapter** buttons at the bottom of the chapter. Navigation wraps cleanly across books.
   - Click the passage button to open the **Bible Selection Dialog**.
2. **Bible Selection Dialog** (`BibleSelectionDialog`):
   - Switch target pane at the top with the **Bible Area** / **Tool Area** toggle.
   - Filter versions in the **Bible Version** dropdown (grouped under **Original languages** and **Translations** headings).
   - Search books by number, abbreviation, full name, English, Traditional Chinese, or Simplified Chinese.
   - Sections (**Old Testament**, **New Testament**, **Apocrypha**) dynamically hide when empty for the selected module.
   - In **Classic 3-column mode**, click a book → chapter → verse (clicking a verse immediately opens it).
   - In **Step-by-step mode** (`simple_bible_menu`), tap a chip or step button (`Book` → `Chapter` → `Verse`) and use the back arrow (`arrow_back`) to revise any earlier step.
3. **Parallel Bible & Swapping**:
   - In **Bible Area** (`area === 1`): click **Open Parallel Bible in Tool Area** (`vertical_split`) to open your **Primary Bible** in Area 2 (or your **Secondary Bible** if Primary is already active in Area 1).
   - In **Tool Area** (`area === 2`): click **Swap Bible Versions** (`swap_horiz`) to exchange the Bible versions between Area 1 and Area 2 in place.
   - When **Sync Scroll** (`syncScrollEnabled`) is active, scrolling either pane aligns the matching verse ID (`vB.C.V`) in the opposite pane (with Septuagint verse-number remapping for OT differences such as Psalm 10 ↔ Psalm 9 or Jeremiah 9 ↔ Jeremiah 8).

### Header Tool Menus

Each Bible reader header exposes contextual menus on the right side of the passage bar:

- **Book Tools** (`collections_bookmark` — tinted `secondary` when a Book Note exists):
  - *Bible Timelines*, *Introduction* (shown only when `HasStudyArticle` is true for the current translation and book), *Book Analysis* sections (*Overview*, *Structural Outline*, *Logical Flow*, *Historical Setting*, *Themes*, *Keywords*, *Theology*, *Canonical Placement*, *Practical Living*, *Summary*), *Book Study* (`MultiTool`), *Book Indexes*, and *Book Note*.
- **Chapter Tools** (`list_alt` — tinted `secondary` when a Chapter Note exists):
  - *Copy Chapter*, *Bookmark Chapter* / *Remove chapter bookmark*, *Bible Audio*, *Bible Podcast*, *Chapter Comparison*, *Chapter Summary*, *Chapter Map* (`Maps`), *Chapter Journey* (`Journey`), *Chapter Study* (`MultiTool`), *Chapter Indexes*, *Chapter Note*, and *Add to Notepad*.
- **Verse Tools** (`format_list_bulleted`):
  - Opens the **Verse Context Menu** for the currently selected verse.
- **Search Selection** (`search`, Bible Area only):
  - Sends any selected text (or the most recent `Verses` query) to **Verses** search scoped to the current **Bible**, **OT**, **NT**, or **current book**.
- **Download** (`download`):
  - Exports the current chapter as **TXT**, **DOCX**, or **XLSX**.

### Verse Context Menu & Semantic Highlighting

Click any **verse number** (or click the **Verse Tools** icon) to open the **Verse Context Menu**:

- **Actions**: *Copy*, *Bookmark Verse* / *Remove bookmark*, *Bible Audio*, *Cross-references* (`Xrefs`), *Treasury*, *Commentary*, *Journey*, *Morphology*, *Verse Comparison* (opens `Verses` with comparison Bibles), *Verse Deep Dive* (`MultiTool`), *Passage Overview* (`MultiTool`), *Verse Indexes*, *Verse Note* (`Notes`), *Add to Notepad*, and *Quote in Agents* (includes both the full verse and any highlighted substring).
- **Highlight Palette**: Apply a semantic color swatch from `store.highlightPalette` (default categories: Key Verse, Promise, Doctrine, Prayer) or click **Clear Highlight** (`format_color_reset`). Highlights persist locally in settings (`verse_highlights`).

### Selection Action Bar

When you highlight non-editable text inside a reader or tool pane (and `selection_action_bar` is not disabled), a floating pill bar appears at the bottom center of the viewport:

- **Share** *(Desktop & Mobile only — hidden on Web via `v-if="!isWebMode"`)*: Uses the Web Share API (`navigator.share`) when available, falling back to clipboard copy.
- **Copy**: Copies the selected text to the clipboard.
- **Lookup**: Dismisses the bar and triggers the English dictionary lookup popup (`useEnglishLookup`).
- **Search Bible**: Opens `Verses` search scoped to the active pane's Bible (using the selected text).
- **Search Tools**: Dropdown menu listing all secondary search tools (`toolMenu.searchToolIds` excluding `Verses`).
- **Verse Note**: Appends the selected text to the current verse's Markdown note and focuses the Notes pane.
- **Quote in Agents**: Sends the selected text as a labeled quote chip to **AccordBible Agents**.
- **Close** (`×`): Dismisses the bar until the selection changes.

### Word, Note & Morphology Tooltips

Hovering (when `hover_tooltip` is enabled in Settings) or clicking any `.tooltip-word` element opens `TooltipPopup`:

- Three tooltip kinds are supported: **Bible Note** (`bn,...`), **Morphology** (`wh`/`wl`/`w` + digits), and **Lexicon** (Strong's / lemma / fallback).
- Clicking a tooltip word pins the card open until you click outside it (or tap close on mobile).
- Audio elements inside tooltips automatically inherit your saved playback speed (`media_rate`) via `attachAudioRateMenus`.

### Reverse Interlinear Overlay on Standard Translations

When **Reverse Interlinear** (`reverse_interlinear`) is enabled in Settings, standard translations (non-original readers) receive superscript Hebrew/Greek glosses (`gloss.bm-rev.bm-rev-heb` or `gloss.bm-rev.bm-rev-grk`) fetched via `GetReverseInterlinear` after each tagged word ID (`wh...`, `wl...`, `w...`).

---

## Developer Reference

### Key Frontend Files

| File | Responsibility |
|---|---|
| `frontend/src/components/bibles/BibleReaderView.vue` | Main chapter reader component for Area 1 and Area 2. Handles chapter loading, `loadChapter()` cancellation guard (`chapterLoad`), swipe navigation, Septuagint alignment (`alignSeptuagintVerse`), LXX mapped word decoration, reverse interlinear injection, header menus, plain-text chapter extraction (`chapterPlain`), and exports. |
| `frontend/src/components/common/BibleSelector.vue` | Compact passage bar above each reader. Maintains live book/chapter/verse lists via `GetBibleBookList`, `GetBibleChapterList`, and `GetBibleVerseList` with `outlineToken` race protection. Exposes `prevChapter()` and `nextChapter()`. |
| `frontend/src/components/common/BibleSelectionDialog.vue` | Shared modal dialog for picking Bible version, book, chapter, and verse. Supports classic 3-column mode and step-by-step mobile mode (`store.settings.simple_bible_menu`). |
| `frontend/src/components/common/VerseContextMenu.vue` | Modal verse action menu (`show(book, chap, verse, bible?, root?)`). Integrates tool navigation, verse comparison, notepad append, Agents quoting, and highlight swatch updates. |
| `frontend/src/components/common/SelectionActionBar.vue` | Fixed bottom floating toolbar bound to `hasWordSelection` and `selectionForSearchWithArea()`. Automatically suppressed inside `INPUT`, `TEXTAREA`, and `contentEditable` elements or when `englishLookupState.visible` is true. |
| `frontend/src/components/common/TooltipPopup.vue` | Positioned popup card bound to `tooltipState`. Calls `attachAudioRateMenus()` on open/update to sync playback speed. |
| `frontend/src/composables/useSyncScroll.ts` | Bidirectional verse-aligned scroll synchronization between `activeArea1Tab` and `activeArea2Tab`. |
| `frontend/src/composables/useTooltip.ts` | Tooltip state, viewport clamping (`placeTooltip`), in-memory cache keyed by `${word}@${lxxMinConf}`, hover/click/pin event listeners, and `showAnchoredTooltip()`. |
| `frontend/src/utils/bibleOptions.ts` | Canonical module ordering (`originalBibleOrder`, `lxxBibleOrder`), legacy alias mapping (`renameBible`), canon guard (`bibleContainingBook`), `groupedBibleOptions`, `chapterComparisonBibles`, `verseComparisonBibles`, `searchableBible`, `activeTranslation`, and book-search helpers. |

### Store State & Settings Keys

- **Navigation & Dialog State (`useAppStore`)**: `activeTab1`, `activeTab2`, `area2Tabs`, `currentBible`, `currentBCV`, `bibleSelectDialogOpen`, `bibleSelectTargetArea`, `syncScrollEnabled`, `noteRevision`, `esdrasAs77`.
- **Relevant Settings (`store.settings`)**:
  - `primary_bible`, `secondary_bible` — default Area 1 / parallel versions.
  - `simple_bible_menu` — switches `BibleSelectionDialog` to the 3-step wizard.
  - `hover_tooltip` — enables hover-triggered tooltips (click-to-open always works).
  - `selection_action_bar` — toggles the floating selection pill bar (`!== false`).
  - `verse_highlights`, `dark_mode`, `notes` — trigger automatic chapter reload in `BibleReaderView.vue`.
  - `verse_comparison_mode`, `verse_comparison_bibles` — control `verseComparisonBibles()`.
  - `lxx_pair_min_conf`, `lxx_show_mapped_words`, `reverse_interlinear`, `media_rate`.

### Go Backend RPCs & `internal/db/bibles.go` Mechanics

| RPC / Function | Purpose |
|---|---|
| `GetBibleChapterHTML(bible, b, c)` | Calls `db.GetBibleChapter(dbPath, b, c)`. Checks the `Bible` table (`SELECT Scripture FROM Bible WHERE Book=? AND Chapter=?`), then falls back to `azariahOdeChapters` (book 72 → Odes 7 & 8), `storedAlternateChapter` (Psalm 151, 1 Esdras, Prayer of Manasseh, Greek Esther), and finally the `Verses` table (wrapping rows in `<verse><vid id="vB.C.V" onclick="luV(V)">V</vid> ...</verse>`). |
| `GetBibleBookList(bible)` | Calls `db.GetBibleBookList`. Reads `SELECT DISTINCT Book FROM Verses WHERE Book > 0 ORDER BY Book` and augments with `withStoredFallbacks()` for books 72, 76, 85, 86, and 192. |
| `GetBibleChapterList(bible, b)` / `GetBibleVerseList(bible, b, c)` | Distinct chapter/verse queries with fallback handlers (`fallbackChapterList`, `fallbackVerseList`). |
| `GetChapterNotesVerses(b, c)` / `HasBookNote(b)` / `HasStudyArticle(bible, b)` | Drive header indicator tints (`chapterHasNote`, `bookHasNote`) and conditional *Introduction* menu item. |
| `GetChapterExport(bible, b, c)` / `ExportTXT` / `ExportDOCX` / `ExportXLSX` | Chapter export pipeline. |
| `GetTooltipData(word)` | Returns `{ description: string }` HTML for notes, morphology, and lexicon popups. |
| `GetReverseInterlinear(bible, b, c)` | Returns `RevGloss[]` (`{ id, word }`) for reverse interlinear rendering. |
| `GetNote(b, c, v)` / `SaveNote(b, c, v, text)` / `GetNotepad()` / `SaveNotepad(text)` | Personal notes and scratchpad persistence. |

### `useSyncScroll.ts` Mechanics & Anti-Feedback Loop

1. `setupSyncScrollForActiveTabs()` uses a generation counter (`setupGen`) and a 300 ms debounce timer before attaching listeners to `.q-scrollarea__container` inside `.${tab1}_scroll` and `.${tab2}_scroll`.
2. On scroll (debounced 40 ms), `getTopVerse()` identifies the first visible `<vid>` (or its non-inline `<verse>` parent) at or above `scrollRoot.top + 8`.
3. `alignVerse()` computes the pixel delta for the matching `<vid>` ID in the target pane, clamps `scrollTop` to `[0, scrollHeight - clientHeight]`, sets `ignoringArea = targetArea`, and clears it after 220 ms (or immediately on user `wheel`, `pointerdown`, or `touchstart`).

### `useTooltip.ts` Positioning & Caching

- `placeTooltip(anchor, card, view, margin=12)` places the card below the anchor unless `card.height > spaceBelow && spaceAbove > spaceBelow`, then clamps horizontally and vertically inside the viewport. On phones (`< 768px`), bottom clearance reserves 64 px for the mobile bar.
- Hover opens after `180 ms`; mouseout hides after `320 ms` unless `pinned === true`.
- Clicking a `.tooltip-word` with `data-bm-lex` skips pinning (so lexicon click handlers own it).
- Cache key is `${word}@${lxxMinConf(store.settings.lxx_pair_min_conf)}`; call `clearTooltipCache()` whenever settings or data change.

### Edge Cases & Numbering Fallbacks

- **1 Esdras (Book 76 vs. 77)**: Septuagint files store 9-chapter 1 Esdras at book `77` with no book `76`. `store.noteEsdrasStorage()` records this in `store.esdrasAs77[renameBible(bible)]`, and `BibleSelector` / `BibleSelectionDialog` map book `76` → `77`. On search, `citeStoredEsdras()` rewrites book `77` back to `76`.
- **Psalm 151 (Book 86)**: Stored as `19:151` in Septuagint files or `90:1` in 1-chapter English files; `retargetChapterVerseIDs()` rewrites `id="v19.151.` → `id="v86.1.` so verse scrolling works seamlessly.
- **Prayer of Azariah (Book 72)**: Synthesized from Odes 7 (`91:7`, vv. 26–45) and Odes 8 (`91:8`, vv. 52–88) when book `72` is absent.
- **Prayer of Manasseh (Book 85)**: Mapped to Odes 12 (`91:12`).
- **Greek Esther (Book 192)**: Detected when book `17:1` mentions both `"mordecai"` and `"dream"`.
- **Book 0 / Chapter 0 / Verse 0**: Chapter `0` verse `0` is reserved for the Book Note; chapter `c > 0` verse `0` is the Chapter Note (or an inscription/preface when present in the Bible module).
- **Canon safety**: `bibleContainingBook()` prevents opening NT books (`40–66`) inside Septuagint-only modules and switches Apocrypha/LXX-only books (`septuagintOnlyBooks`) to an installed Septuagint edition.

### Extension Guide

- **Adding a new Bible module alias**: Add a `case` entry to `renameBible()` in `frontend/src/utils/bibleOptions.ts` (and mirror in `VerseSearchView.vue`'s `installedBible()` if it must map to `AHGB` for text search).
- **Adding a Verse Context Menu action**: Add a `<q-item>` inside `VerseContextMenu.vue` using `passageOpts()` and `store.openInArea2(tool, opts, true)`.
- **Adding a Selection Action Bar button**: Add a `<q-btn>` in `SelectionActionBar.vue`, read `selectionForSearchWithArea()`, set `dismissed.value = true`, and dispatch the action.
- **Adding a Chapter/Book export format**: Extend `exportFile()` in `BibleReaderView.vue` and wire the new Go exporter RPC.
