# Original-Language Bibles (`AHGB` & `ARLXX` Families)

AccordBible provides **five Hebrew/Greek original-language modes** (`AHGB` family, built on **BHS5** and **OGNT**) and **six Septuagint modes** (`ARLXX` family, main and alternate editions), complete with instant hover tooltips, word/lemma audio, clause-level and cross-language mutual highlighting, reverse interlinear glosses, and Hebrew–Septuagint alignment.

---

## User Guide

### Choosing the Right Edition

| Code | Name | Legacy Aliases | Best For |
|---|---|---|---|
| **`AHGB`** | Accord Hebrew-Greek Bible (Reader Edition) | `ORB`, `OHGB` | Fluent reading of clean Hebrew (`RTL`) and Greek (`LTR`) text with instant hover help |
| **`AHGB-Int`** | Accord Hebrew-Greek Bible (Interlinear Edition) | `OIB`, `OHGBi` | Word-by-word study showing manuscript form, lexeme, Strong's link, and gloss |
| **`AHGB-Par`** | Accord Hebrew-Greek Bible (Parallel Edition) | `OPB` | Comparing original clauses directly beside 2 OT + 2 NT translations |
| **`AHGB-Dis`** | Accord Hebrew-Greek Bible (Discourse Edition) | `ODB` | Tracing syntax, main verbs, and embedded speech/quotations with an aligned translation |
| **`AHGB-Lin`** | Accord Hebrew-Greek Bible (Linguistic Edition) | `OLB` | Clause-level structural highlighting and grammatical diagramming |
| **`ARLXX` / `ARLXX-a`** | Accord Rahlfs Septuagint (main / alternate) | `LXX`, `LXX-a` | Reading Left-to-Right Greek Septuagint; audio uses the `LXX` / `LXX-a` libraries |
| **`ARLXX-Int` / `ARLXX-Int-a`** | Septuagint Interlinear (main / alternate) | `LXX-int`, `LXX-Int`, `ARLXX-int`, `*-a` | Word-by-word Greek Septuagint interlinear |
| **`ARLXX-Par` / `ARLXX-Par-a`** | Septuagint Parallel (main / alternate) | `ARLXX-par`, `ARLXX-par-a` | Each Greek clause displayed beside two translations from `~/accordbible/data/clauses_lxx` (defaults: `ABT-LXX-L` + `ABT-LXX`, or `ABT-LXX-L-a` + `ABT-LXX-a`) |
| **`ABT-LXX` / `ABT-LXX-a`** | English LXX Translation | — | English Septuagint tagged with `wl` IDs for mutual highlighting and verse audio |

### Left Menu Visibility

- **AHGB Bibles** is enabled by default in the left drawer (`AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`).
- **ARLXX Bibles** and **ARLXX-a Bibles** start turned off in Settings. Enable either toggle and save to display its three editions in the left drawer.
- **More Bibles** always lets you open any installed edition regardless of drawer toggles.

### Detailed Mode Guide

1. **`AHGB` — Reader Edition**: Clean BHS5 Hebrew (OT, RTL) and OGNT Greek (NT, LTR). Hover or click any word for parsing, Strong's links, and pronunciation audio.
2. **`AHGB-Int` — Interlinear Edition**: Pairs every original word with its lexeme, Strong's number link (`wlex`), and gloss so readers at any language level can trace roots and word order.
3. **`AHGB-Par` — Parallel Edition**: Displays each original clause alongside two OT translations (`opb_ot_trans1`, `opb_ot_trans2`, default `KJV` & `NET`) and two NT translations (`opb_nt_trans1`, `opb_nt_trans2`, default `KJV` & `NET`).
4. **`AHGB-Dis` — Discourse Edition**: Injects one OT translation (`odb_ot_trans`) and one NT translation (`odb_nt_trans`) directly into the clause tree, distinguishing main verbs and direct speech/quotations.
5. **`AHGB-Lin` — Linguistic Edition**: Adds interactive clause markers (`c1` / `°°`) and clause-level highlighting to isolate modifiers, conjunctions, and relative clauses.
6. **`ARLXX-Par` / `ARLXX-Par-a` — Septuagint Parallel**: Injects two clause-aligned translations into `<trans1></trans1><trans2></trans2>` slots using `clauses_lxx` databases configured by `arlxx_par_trans1`, `arlxx_par_trans2`, `arlxx_par_a_trans1`, and `arlxx_par_a_trans2`.

### Hover Tooltips, Lexicon Links & Audio

- **Instant Hover Tooltips** (toggle `hover_tooltip` in Settings; click always works):
  - Shows manuscript form, transliteration, lemma, Strong's / `MorphologyLXX` (`L70...`) number, full morphological parsing, gloss, and concise lexicon definition.
  - Click `<wlex>` entries or Strong's links inside the tooltip to open full entries in **Lexicons** (`Morphology` / `MorphologyLXX`).
- **Word & Lemma Audio**:
  - Play **BHS5** (Hebrew), **OGNT** (Greek NT), and **ARLXX / LXX / LXX-a** (Septuagint) word recordings directly inside the tooltip. Playback speed is remembered across sessions (`media_rate`).
- **Hebrew–Septuagint Partner Line**:
  - Even when the opposite Bible is closed, the tooltip names the aligned partner word(s) from `mapping_BHSA_LXX.sqlite` with direct lexicon links beneath each partner.

### Mutual Highlighting & Hebrew–Septuagint Pairs

Resting your pointer on a word across any open original-language or aligned English pane simultaneously highlights:

1. **The clause** containing the word (`cl`, `ch`, or `c` class/ID → `#5a64b0` in dark mode, `PAPAYAWHIP` in light mode).
2. **Matching Strong's / `L70...` occurrences** across panes (`G*`, `H*`, `L*` classes → `#5d85fc` in dark mode, `#E7EDFF` in light mode).
3. **The focal word itself** (`w*`, `wh*`, `wl*` IDs → `#f9a8d4` with `#1f2937` text in dark mode, `#C9CFFF` in light mode).
4. **Cross-language Hebrew ↔ Septuagint partners** (`wh*` ↔ `wl*`), including aligned English words in `ABT-LXX` / `ABT-LXX-a` that carry the same `wl` ID.

### Mapped Words, Verse Alignment & Pairing Threshold

- **Septuagint pairing threshold** (`lxx_pair_min_conf` in Settings): Adjustable from **30 to 97** (default **50**). Higher values keep only stronger word-alignment links. The exact same threshold governs mutual highlighting, tooltips, inline mapped words, verse alignment, and Verse Comparison.
- **Mapped words** (`lxx_show_mapped_words`): Displays each word's partner(s) inline right after the word (`.bm-lxx-partner.is-greek` or `.is-hebrew`). Words with no partner at the active confidence threshold receive a dotted underline (`.bm-lxx-gap`).
- **Verse-number alignment with Sync Scroll**: When **Sync** is on and one pane is Hebrew/English while the other is Septuagint (OT books `1–39`), opening a chapter automatically resolves verse-number differences (e.g., Psalm 10 ↔ Psalm 9:22, Jeremiah 9 ↔ Jeremiah 8:23). Moving the second pane manually leaves it where you put it.
- **Verse Comparison alignment**: In the **Compare Translations** dialog (`VerseSearchView.vue`), OT comparisons render an ordered **Hebrew → Septuagint** alignment table showing `pair`, `hebrew`-only, and `greek`-only rows with glosses, including 1-to-many Hebrew→Greek mappings.

### Reverse Interlinear Overlay

With **Reverse Interlinear** (`reverse_interlinear`) turned on in Settings:

- **`AHGB`** shows the `Translation` gloss from `morphology.sqlite` after each Hebrew or Greek word (`gloss.bm-rev.bm-rev-en`).
- **`ARLXX` and `ARLXX-a`** show `RefinedTranslation` from `morphologyLXX.sqlite`.
- Standard translations show Hebrew/Greek glosses (`bm-rev-heb` / `bm-rev-grk`).
- Empty glosses (e.g., אֵת or ὁ) leave the word plain.
- **`AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`, `ARLXX-Int*`, and `ARLXX-Par*`** are intentionally skipped by this overlay because they already display interlinear or parallel layers.

### Desktop, Web & Mobile Notes

- On **Desktop/Web**, hover highlighting works across side-by-side panes immediately as the pointer moves.
- On **Mobile/Touch**, tapping a word opens and pins the tooltip popup with a close button, and horizontal swipe navigates chapters without interfering with text selection.
- When **Original Lookup** is first needed (opening any `AHGB`/`ARLXX`/original reader), the frontend warms the in-memory lookup tables asynchronously via `WarmOriginalLookup` so subsequent hovers stay instant.

---

## Developer Reference

### Key Frontend Files

| File | Responsibility |
|---|---|
| `frontend/src/composables/useOriginalHighlight.ts` | Global delegated `mouseover`, `mouseout`, and `click` listeners, plus legacy inline `window.hl1(id, cl, sn)` and `window.hl0(id, cl, sn)` handlers. |
| `frontend/src/composables/lxxHighlight.ts` | Stores chapter-scoped Hebrew–Greek pair maps (`setLXXPairs`), computes canonical IDs (`canonicalWordId`), looks up partners (`lxxPartnerIds`), and injects DOM overlays (`decorateLXXWords`, `decorateReverseInterlinear`). |
| `frontend/src/components/bibles/BibleReaderView.vue` | Triggers `WarmOriginalLookup`, calls `GetLXXHebrewPairs` for OT chapters (`1–39`), calls `alignSeptuagintVerse()` on Area 2 when Sync is on, and runs `decorateLXXWords` / `decorateReverseInterlinear` after paint. |
| `frontend/src/utils/bibleOptions.ts` | Defines `originalBibleOrder`, `lxxBibleOrder`, `legacyOriginal`, `renameBible()`, `isSeptuagintReader()`, `isOriginalChapterBible()`, `isOriginalTextBible()`, `septuagintAudioModule()`, and `searchableBible()`. |

### Highlighting & Selector Mechanics (`useOriginalHighlight.ts`)

- **Target discovery**: `highlightTarget()` walks up to `heb[id], grk[id], en[id], zh[id], eng[class]`, falling back to `cl[id]`. Elements with inline `onmouseover` / `onmouseout` attributes are skipped by the delegated handler so legacy `window.hl1` / `hl0` calls don't double-fire.
- **Word ID normalization**: Numeric IDs (`w000123` / `w123`) and LXX IDs (`wl000123` / `wl123`) generate dual selectors matching both zero-padded (6-digit) and unpadded forms.
- **Clause selector rules**:
  - `cl<N>` (Septuagint parallel) → `.cl<N>, #c<N>`
  - `c<N>` / `ch<N>` (AHGB) → `.c<N>` / `.ch<N>`
  - Inline `hl1(id, cl, sn)` with `l<N>` → `.cl<N>, #c<N>`
- **Lexicon click handler**: Clicking `<wlex>` reads `data-sn`, or inspects the nearest `.int` ancestor's `heb[class], grk[class]` for `/^[HGL]\d+$/`, and invokes `window.emitEvent('lex', [sn])` unless wrapped in a `<ref onclick=...>`.

### LXX Pair Store & DOM Decoration (`lxxHighlight.ts`)

- `lxxMinConf(value)` clamps the threshold to `[30, 97]` with default `50`.
- `canonicalWordId(raw)` normalizes `wh0012`, `h12` → `wh12` and `wl0012`, `l12` → `wl12`.
- `setLXXPairs(book, chapter, conf, pairs)` updates `chapters` map and calls `rebuild()`, populating bidirectional `partners` (`Map<string, string[]>`) and `partnerWords` (`Map<string, string[]>`) for all chapters matching `activeConf`.
- `decorateLXXWords(root, show)`: Removes previous `.bm-lxx-partner` spans and `.bm-lxx-gap` classes. When `show === true`, iterates `[id^="wh"], [id^="wl"]`, adds `.bm-lxx-gap` if unmapped, or inserts `<span class="bm-lxx-partner is-greek|is-hebrew">` immediately after the word.
- `decorateReverseInterlinear(root, words, show, onlyBible?)`: Removes stale `gloss.bm-rev` elements. Allows `AHGB`, `ARLXX`, and `ARLXX-a` (`originalGlossBibles`) to receive English glosses (`bm-rev-en`); skips all other original-language editions (`data-bm-original="1"` or `isOriginalTextBible(named)`).

### Go Backend RPCs & SQLite Mechanics

| Module / Function | File | Details |
|---|---|---|
| `InjectOriginalDiscourseVerses` / `WrapDiscourseTranslation` | `internal/db/bibles.go` | Replaces `<trans></trans>` directly after `<vid ...>` in `ODB.bible` and wraps translations in `<txt>...</txt>` before `<div class='bhsa'>` or `<div class='e'>`. |
| `InjectOriginalParallelClauses` / `InjectLXXParallelClauses` | `internal/db/bibles.go` | Loads `SELECT ClauseID, Translation FROM clauses WHERE Book=? AND Chapter=?` from two clause DBs and replaces `<trans1></trans1><trans2></trans2>` inside each `<cl>...</cl>` block. Matches `ch(\d+)` (AHGB OT), `<cl id="c(\d+)">` (AHGB NT / `ARLXX-Par-a`), and `cl(\d+)` (`ARLXX-Par`). |
| `LXXHebrewPairs(dataDir, book, chapter, minConf)` | `internal/db/lxx_map.go` | Queries all four index tables in `mapping_BHSA_LXX.sqlite`: `hebrew_to_greek_main`, `hebrew_to_greek_alternate` (by `HebrewBook, HebrewChapter`), and `greek_main_to_hebrew`, `greek_alternate_to_hebrew` (by `GreekBook, GreekChapter`). Deduplicates `[hebrew, greek]` pairs. |
| `MapLXXVerse(dataDir, book, chapter, verse, fromLXX, alternate, minConf)` | `internal/db/lxx_map.go` | Picks the target `(chapter, verse)` with the highest count of mapped words meeting `CAST(Conf AS INTEGER) >= minConf`. When `alternate` is true, tries the alternate table first, then falls back to main. |
| `LXXVerseAlign(...)` | `internal/db/lxx_map.go` | Builds ordered `LXXAlignRow[]` (`pair`, `hebrew`, `greek`) using `mergeLXXAlign()` and fills glosses via `morphGloss()` (`Translation` for Hebrew `Book<40`, `LiteralTranslation` with `Interlinear` fallback for Greek). |
| `LXXPartnerHTML(...)` | `internal/db/lxx_map.go` | Generates `<span class="bm-lxx-tip">` tooltip HTML listing aligned partner words and `morphLexiconLine()` links. |
| `ReadWordNote` / `WordNoteAudioHTML` / `LinkSBLStrong` / `ParsingDescription` | `internal/db/bibles.go` | Reads `Note` table entries in LXX/SBLGNT modules, builds `<audio>` tags from `audio/bibles/<mod>/default/<b_c>/<mod>_<b>_<c>_<v>_<wordID>.mp3`, converts SBL `searchBible(...,'S976')` to `lex('G976')`, and extracts `<mdesc>` glosses for parsing codes (cached in `parsingDescCache`). |
| `MorphologyRefsIn` / `MorphologyBreakdownIn` | `internal/db/bibles.go` | Parses `^([EGHL][0-9]+)\|(.*)$` queries, supporting `@CODE` prefix matching on `MorphologyCode` and LIKE patterns on `Morphology` (plus trailing-comma normalization for Septuagint rows). |

### Relevant Settings Keys

`opb_ot_trans1`, `opb_ot_trans2`, `opb_nt_trans1`, `opb_nt_trans2`, `odb_ot_trans`, `odb_nt_trans`, `arlxx_par_trans1`, `arlxx_par_trans2`, `arlxx_par_a_trans1`, `arlxx_par_a_trans2`, `lxx_pair_min_conf`, `lxx_show_mapped_words`, `reverse_interlinear`, `hover_tooltip`, `dark_mode`, `media_rate`.

### Edge Cases & Gotchas

- **Main vs. Alternate Septuagint**: `LXXAlternate()` returns true for names ending in `-a`, plus `lxx2` and `lxx2i`. `LXXMorphSource()` returns `"alternate"` **only** when every Septuagint Bible in the search list is an alternate edition.
- **SBLGNT Strong's vs. Lexeme IDs**: `sblStrongSearchRe` converts 1–4 digit `S(\d{1,4})` codes to `lex('G$2')`, while leaving 5-digit lexeme IDs (e.g., `S70971`) as verse searches.
- **Audio fallback candidates**: For `ARLXX` main, `WordNoteAudioHTML()` checks `ARLXX` (`/arlxx_audio`) then `LXX` (`/lxx_audio`); for alternate, `ARLXX-a` (`/arlxx_a_audio`) then `LXX-a` (`/lxx_a_audio`).
- **Reverse interlinear scope guard**: Calling `decorateReverseInterlinear` with `onlyBible` updates only `.bm-chapter[data-bm-bible]` matching `renameBible(onlyBible)`, leaving parallel panes untouched.
- **Trailing commas in LXX morphology**: `morphologyWhere()` tests both `Morphology LIKE ?` and `(Morphology || ',') LIKE ?` so queries like `L70001|noun,%` work identically across Hebrew/Greek and Septuagint tables.

### Extension Guide

- **Adding a new original-language reader variant**: Add the code to `originalBibleOrder` or `lxxBibleOrder` in `bibleOptions.ts`, update `originalBibleLabels`, `renameBible()`, and (if it should show reverse interlinear glosses) `originalGlossBibles` in `lxxHighlight.ts`.
- **Adding a new clause injection format**: Extend `clBlockRe` / `cidRe` in `internal/db/bibles.go` and register the new watcher setting keys in `BibleReaderView.vue`.
- **Supporting another word-ID prefix**: Update `canonicalWordId()`, `wordIdSelector()`, and `reverseWordId()` in `lxxHighlight.ts`, plus `lxxWordKind()` in `internal/db/lxx_map.go`.
