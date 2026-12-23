# Word Morphology (`Morphology`)

The **Word Morphology** tool displays word-by-word grammatical parsing for every Hebrew and Greek word in a verse, backed by `morphology.sqlite` (MT/NT) and `morphologyLXX.sqlite` (Septuagint).

---

## User Guide

### What It Does
Translations often smooth over grammatical nuances that carry real theological weight:
- **Greek Verb Tense, Voice & Mood**: Distinguish an aorist snapshot from a present continuous command, or a passive from an active verb.
- **Hebrew Stems (Binyanim)**: See whether a verb is *Qal*, *Piel*, *Hiphil*, *Niphal*, etc.
- **Pronouns, Cases & Number**: Verify singular vs. plural "you", genitive/dative constructions, and exact lexical roots.
- **Septuagint Support**: When a Septuagint Bible (`ARLXX`, `ABT-LXX`, `LXX`, etc.) is active, the tool automatically switches to `morphologyLXX.sqlite` (with `-a` editions reading the `alternate` source).

### Step-by-Step Usage
1. **Open Morphology**: Choose **Morphology** from the Left Drawer, Tool Tab `+` menu, a verse's **Context Menu**, or **Verse Indexes → Verse Tools**.
2. **Navigate**:
   - Type a verse reference (e.g. `John 1:1` or `Genesis 1:1`) and press `Enter` or click **Search**.
   - Use **Previous (`chevron_left`)** and **Next (`chevron_right`)** buttons to step verse by verse; stepping updates the linked Bible tab when synced.
3. **Inspect Word Cards**: Each card displays the surface form (`<heb>`/`<grk>`), clickable lexeme, interlinear/gloss, optional spoken translation, transliteration, pronunciation, and orange grammatical tag chips.
4. **Filter Tags & Run Morphology Search**:
   - Click individual orange tag chips to toggle them on/off (all enabled by default).
   - Click a Bible button (`AHGB`, `AHGB-Int`, your primary/secondary Bible, or installed LXX Bibles for Septuagint mode) to search for matching `<formId>|<tag>,%` occurrences in a **Verses** tab.
5. **Deep-Dive Action Buttons**:
   - **Forms**: Opens the word's morphology entry in `Morphology` (or `MorphologyLXX` for LXX).
   - **Word Study**: Opens the **Original Word Study** tab (`WordStudy`).
   - **By Form**: Opens `ConcordanceMorphology` (when installed; hidden for `L` Septuagint IDs).
   - **By Book**: Opens `ConcordanceBook` (when installed; hidden for `L` Septuagint IDs).
   - **Lexicon**: Opens the Strong's / lexical entry in **Lexicons** (`TBESH`, `TBESG`, or `MorphologyLXX`/`LXX`).
6. **Copy & Export (`download` menu)**: Copy plain text summary or export all 15 columns as **`.xlsx`**.

### Septuagint Mode
When the active reader Bible is a Septuagint edition (detected by `isLXXBible(readerBible)`):
- Each word uses DOM id `wl<word_id>` instead of `w<word_id>` (or `wh<word_id>` for Hebrew OT) so hover tooltips preserve the Hebrew partner.
- Editions ending in `-a` (e.g. `ARLXX-a`, `ABT-LXX-a`) query `source = "alternate"`; others query `source = "main"`.
- Search buttons list installed Septuagint editions (prioritizing the active one, then `ARLXX`, `ARLXX-a`, `ARLXX-Int`, `ARLXX-Int-a`, `ARLXX-Par`, `ARLXX-Par-a`, `ABT-LXX`, `ABT-LXX-a`).
- Morphology searches like `L706192|Noun,%` query `morphologyLXX.sqlite`.

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Opens in the Tool Area (Area 2) or inside a **Multi-Tool** workspace pane; exports open a native save dialog.
- **Web**: Identical `MorphologyTool.vue` UI; XLSX export triggers a browser download.
- **Mobile**: Compact toolbar with `enterkeyhint="go"` and stacked word cards with wrapping tag chips and action buttons; toolbar hides in minimal mode (`.bm-minimal-hide`).

---

## Developer Reference

### Frontend Architecture
- **Component**: [MorphologyTool.vue](file:///Users/admin/dev/web/frontend/src/components/tools/MorphologyTool.vue)
- **Props**: `{ tab: TabItem }` (`tab.b`, `tab.c`, `tab.v`, optional `tab.bible`)
- **Utilities / Composables**:
  - `isLXXBible` from `frontend/src/composables/lxxHighlight.ts`
  - `originalBibleOrder` from `frontend/src/utils/bibleOptions.ts`
- **Store State (`useAppStore`)**:
  - `activeTab1?.bible`, `settings.primary_bible`, `settings.secondary_bible`, `settings.greek_lexicon` (default `'TBESG'`), `settings.hebrew_lexicon` (default `'TBESH'`)
  - `resources.bibles`, `resources.lexicons`
- **Local State**:
  - `words: Ref<MorphWord[]>`
  - `passage: Ref<string>`
  - `selected: Record<number, boolean[]>` (per-word chip toggles; reset on verse reload)
- **Query Builder**: `queryFor(w)` joins `[formId(w), ...enabledTags]` with `|`, emitting `${el},%` for index `0` and `%,${el},%` for later positions.

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetMorphology(b, c, v int, bible string) []db.MorphWord`
  - Routes LXX Bibles to `morphologyLXX.sqlite` via `db.FetchMorphologySource(morphDB, b, c, v, source)` (`"alternate"` if `db.LXXAlternate(bible)`, else `"main"`).
  - Routes MT/NT Bibles to `morphology.sqlite` via `db.FetchMorphology(morphDB, b, c, v)`.
- `func (a *App) FindReferences(query string) []map[string]int`
- `func (a *App) ExportXLSX(defaultName string, headers []string, rows [][]string, sheetName string) (string, error)`

### Backend & Data Layer ([tools.go](file:///Users/admin/dev/web/internal/db/tools.go))
- **Files**: `~/accordbible/data/morphology.sqlite` and `~/accordbible/data/morphologyLXX.sqlite` (resolved via `a.cfg.ResolveDB(..., custom)`).
- **SQLite table**: `morphology`
- **Columns (`MorphWord`)**: `WordID`, `ClauseID`, `Book`, `Chapter`, `Verse`, `Word`, `LexicalEntry`, `MorphologyCode`, `Morphology`, `Lexeme`, `Transliteration`, `Pronunciation`, `Interlinear`, `Translation`, `Gloss` (ordered by `WordID`).

### Edge Cases & Maintenance
- Empty tag chip `'unknown'` and trailing commas in `morphology` are stripped by `codes(w)`.
- `spoken(w)` hides `w.translation` when it duplicates `w.interlinear || w.gloss` case-insensitively.
- `searchIn` warns with `Select morphology to search for first!` if `formId(w)` is empty or all tag chips are deselected.
- Empty verses show `No morphology for this verse.`
- Note: the current Vue UI provides **Copy** and **XLSX** in its download menu.
