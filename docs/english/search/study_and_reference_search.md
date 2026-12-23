# Study & Reference Search

AccordBible unifies **12 specialized reference & discovery tools**—plus the **API** command console—inside a shared, keyboard-friendly search and reader view (`ReferenceSearchView.vue`). Most tools support instant browsing, live prefix suggestions, offline fuzzy/phonetic/WordNet matching, article-body fallback search, and native exports.

---

## User Guide

### Overview & Opening with Selected Text

Highlight any word, name, or phrase in the Bible Area or Tool Area, then open any search tool from the **Left Drawer** or the **`+` Add Tool Tab** menu (`Parallels`, `Promises`, `Topics`, `Relationships`, `Characters`, `Names`, `Maps`, `Journey`, `Locations`, `Dictionaries`, `Encyclopedias`, or `Lexicons`). The tool opens and searches your selected text automatically (Bible Area selection takes priority when both panes have text selected).

### Tool Directory

#### Topical & Thematic Collections
- **`Promises`** (`PROMISES`): Curated topical promises grouped by life situation and theme; displays linked verses inline with clickable references.
- **`Parallels`** (`PARALLEL`): Gospel harmonies and Old Testament historical parallels (e.g., Kings/Chronicles) displayed with clickable verse links.
- **`Topics`** (`exlbt`): Classic topical indexes including:
  - `HIT` — Hitchcock's New and Complete Analysis of the Bible
  - `NAV` — Nave's Topical Bible
  - `TCR` — Thompson Chain References
  - `TOR` — Torrey's New Topical Textbook
  - `TOP` — Topical Bible

#### Dictionaries, Encyclopedias & Lexicons
- **`Dictionaries`**: 15 classic works (e.g., Easton's `EAS`, Smith's `SBD`, Fausset's `FAU`, Vine's NT Words `VNT`, Bullinger's Figures of Speech `FOS`, Freeman's Manners and Customs `BMC`). Supports `<PREFIX>:::<term>` queries to prefer a specific dictionary.
- **`Encyclopedias`**: Searchable module picker (remembers `favorite_encyclopedia`, default `ISB`) covering 6 major multi-volume works (`ISB`, `HAS`, `DAC`, `DCG`, `KIT`, `MSC`). Supports `<TABLE>:::<term>` queries.
- **`Lexicons`**: Searchable module picker (remembers `favorite_lexicon`) covering **TBESH** (Hebrew), **TBESG** (Greek), **BDB** / **BDBE**, **BDAG**, **HALOT**, **CHALOT**, **LSJ**, **Morphology**, **MorphologyLXX**, and custom `.lexicon` databases. Automatically switches lexicon when opening typed IDs:
  - `E<digits>` → `Morphology`
  - `L<digits>` → `MorphologyLXX`
  - `BDBE...` / `BDB...` → `BDBE` / `BDB`
  - `BDAG` / `HALOT` / `CHALOT` / `LSJ` → matching module
  - `H<digits>` → configured `hebrew_lexicon` (default `TBESH`)
  - `G<digits>` → configured `greek_lexicon` (default `TBESG`)
  - `<LEXICON>:::<term>` → switches explicitly to `<LEXICON>`.

#### People, Places & Visual Tools
- **`Characters`** (`exlbp`): Biographical profiles with a **Relationships** (`hub`) quick button linking straight to the character's relationship graph in the next tab.
- **`Names`**: Search **2,619+ biblical names** or meanings (sorted using your UI language locale). Each row includes a **Search** menu (`Characters`, `Locations`, `Dictionaries`, `Encyclopedias`) and a **Remove** (`×`) button. Cross-references formatted as `See <Name>` are clickable jumps.
- **`Relationships`**: Displays related biblical figures with relationship labels and `related_person_id`.
- **`Locations` & `Maps`** (`exlbl`): Geographic profiles accompanied by an inline **OpenStreetMap + Leaflet** map (`280px` height) with a clickable pin popup, **Restore Center** (`center_focus_strong`) button, and a **Maps** button to open the full map view in the next tab.
- **`API`**: Markdown command console (default `.help`, e.g., `verses:::John 3:16`).

### Navigating Entries, Suggestions & Exports

- **Entry List Drawer**: Toggle with the menu icon (`menu` / `menu_open`). Leave the search box empty and press Enter (or switch Lexicon/Encyclopedia) to browse entries **80 at a time** with the **More...** button.
- **Live Suggestions & Keyboard Shortcuts**:
  - Typing **2+ characters** (without `:::`) triggers live suggestions after a **180 ms** debounce for `Lexicons`, `Dictionaries`, `Encyclopedias`, `Topics`, `Characters`, and `Locations`.
  - Use **Arrow Down / Arrow Up** to navigate suggestions, **Tab** to accept, **Escape** to close, and **Arrow Up** (when the box is empty) or the **history** icon to restore the last query.
- **Similar-Match Fallback**: When an exact title isn't found, AccordBible runs offline **fuzzy + biblical phonetic + WordNet** matching, opens the entry list drawer automatically, and notifies you to select from the closest matches.
- **Show All Verses Button**: Whenever an active key or query matches a recognized study index prefix (e.g., `BP`, `BL`, `HIT`, `NAV`, `TCR`, `TOR`, `TOP`, `EAS`, `SBD`, `ISB`, `HAS`, etc.), a **Show All Verses** (`auto_stories`) button opens all linked verses in the `Verses` search tab.
- **Exports** (`download` menu):
  - Most tools export the active article as **TXT** or **DOCX**.
  - **`Names`** exports the full displayed list as **TXT** or **XLSX** (`Name`, `Meaning` columns).

### Desktop, Web & Mobile Experience

- On **Desktop/Web**, the entry list sidebar sits beside the reading pane (`280px` wide) and remains open as you browse.
- On **Mobile** (`< 768px`), selecting an entry automatically closes the entry list drawer (`showEntries = false`) so the full article and map get the full screen width.

---

## Developer Reference

### Key Frontend File

`frontend/src/components/search/ReferenceSearchView.vue`

- **Single shared view** switched by `props.tab.title`: `Lexicons`, `Dictionaries`, `Encyclopedias`, `Topics`, `Characters`, `Locations`, `Maps`, `Names`, `Relationships`, `Promises`, `Parallels`, and `API`.
- **Pagination**: `lexiconPage = 80`; `moreEntries()` appends deduplicated rows using `appendHits()`.
- **Leaflet map integration**: `showLocationMap()` mounts `L.map` against `${store.mediaBaseURL}/maptile/{z}/{x}/{y}.png`, creates a custom `bm-map-pin` `divIcon`, binds an escaped popup link calling `openPlaceMap()`, and invalidates map size after `200 ms` (and `50 ms` on `onActivated`).
- **Dark mode refresh**: Watching `store.settings.dark_mode` re-runs `selectItem()` for the active entry so backend HTML theme colors update immediately.
- **Index verse regex**: `indexPrefixes` detects `/^(BP|BL|HIT|NAV|TCR|TOR|TOP|AMT|BBD|BMC|BUC|CBA|DRE|EAS|FAU|FOS|HBN|MOR|PMD|SBD|USS|VNT|DAC|DCG|HAS|ISBE|ISB|KIT|MSC)\d+$/` to show the **Show All Verses** button.

### Go Backend RPCs

| Tool | Browse / Suggest / Search RPCs | Detail RPC |
|---|---|---|
| `Lexicons` | `ListLexiconTopics(lex, '', offset, 80)`, `SearchLexiconTopics(lex, term, offset, 80)` | `GetLexiconEntry(lex, topic)` |
| `Dictionaries` | `ListDictionaryTitles(offset, 80)`, `SearchDictionaryTitles(term, limit)` | `GetDictionaryEntry(key)` |
| `Encyclopedias` | `ListEncyclopediaTitles(enc, offset, 80)`, `SearchEncyclopediaTitles(enc, term, offset, 80)` | `GetEncyclopediaEntry(enc, key)` |
| `Topics` / `Characters` | `ListEXLBTitles(tbl, offset, 80)`, `SearchEXLBTitles(tbl, term, limit)` | `GetEXLBEntry(tbl, key)` (`exlbt` / `exlbp`) |
| `Locations` / `Maps` | `ListEXLBTitles('exlbl', offset, 80)`, `SearchEXLBTitles('exlbl', term, limit)` | `GetLocationArticle(key)` (`{ html, name, lat, lng }`) |
| `Names` | `GetBibleNames(q)`, `SearchBibleNames(q)` | Inline meaning (`extra`) |
| `Relationships` | `GetPeopleRelationships(q)` | Inline formatted string |
| `Promises` / `Parallels` | `GetCollectionList('PROMISES'\|'PARALLEL', q)` | `GetCollectionVerses(table, key, bible)` |
| `API` | — | `ExecuteAPIQuery(q \|\| '.help')` (rendered via `marked.parse`) |

### `internal/db/fuzzy.go` Mechanics

1. **Title database resolution (`StudyTitlesPath`)**: Prefers `<dataDir>/study_titles.sqlite`; transparently falls back to `<dataDir>/vectors/<legacyFile>` for older installations.
2. **In-memory cache (`loadFuzzyTitles`)**: Precomputes `norm` (diacritic-folded lowercase), `words`, `phonetic`, and `trigrams` per entry. Stored in an LRU cache of max **`fuzzyTitlesMax = 6`** `(dbPath|table)` tables (`ClearFuzzyTitleCaches()` releases it).
3. **Allowed tables (`safeFuzzyTable`)**: All `safeStudyTable()` tables plus `PARALLEL` and `PROMISES`.
4. **Phonetic normalization (`biblicalPhonetic`)**: ASCII-only transliteration folding (`ph→f`, `ch/ck/qu→k`, `ae/oe→e`, `ou/oo→u`, `ee/ie/ei→i`, `c→k`, `z→s`, `y→i`, `j→y`, `w→v`), duplicate-letter collapsing, and trailing silent `h`/`e` stripping (for words > 4 chars)—handling variants like *Melchisedek/Melchizedek*, *Caesarea/Cesarea*, and *Elijah/Eliya*.
5. **Multi-signal scoring (`SearchStudyFuzzy`)**:
   - Exact normalized match: **`1.0`**; Chinese/English Bible-name alternate match: **`0.95`**.
   - Full-string **Damerau–Levenshtein** (`editSimilarity`, max length diff guard `> 6` / ratio `> 0.5`) and padded **character trigram Jaccard** (`× 0.92`).
   - Per-word scoring: exact (`1.0`), phonetic match (`0.92`), prefix (`0.86`), word edit similarity (`× 0.90`), phonetic edit similarity (`× 0.84`), WordNet lemma (`0.84`), WordNet synonym (`0.72`).
   - Exact word-count bonus (`+0.04` when `avg > 0.7`).
   - Minimum threshold **`0.52`**; sorted by score descending, then title length ascending.
6. **WordNet expansion (`ExpandEnglishTerms`)**: Queries `english.sqlite` (`morph_exc`, `entries`, `senses`, `synsets`, top **3** senses, single-word synonyms only) alongside archaic & morphy rules.
7. **Article-body fallback (`SearchStudyContentFallback`)**: When title + fuzzy search yields nothing, searches article bodies (`LIKE` with escaped wildcards, AND-ed across up to **4** words) inside `data/dictionary.data` (`Dictionary`), `data/encyclopedia.data` (`DAC`, `DCG`, `HAS`, `ISB`, `KIT`, `MSC`), or `data/exlb3.data` (all other study tables).

### Edge Cases & Gotchas

- **Lexicon auto-switch on Enter vs. Open**: `openingLexicon()` always switches to the lexicon matching the Strong's/morph prefix when opening a tab from a Bible link. `enterLexicon()` avoids jumping away from morphology lexicons (`Morphology`, `MorphologyLXX`, `ConcordanceMorphology`, `ConcordanceBook`) when a user explicitly searches inside one.
- **Similar-match UX**: When the backend sets `similar: true`, the view intentionally skips auto-selecting the first result and opens the entry drawer (`showEntries = true`) so the user picks the intended topic explicitly.
- **Missing articles notification**: For non-Lexicon/non-API meaning-search tools, an empty result triggers a warning toast noting local meaning search (`paraphrase-multilingual`).
- **Stale suggestion suppression**: `loadSuggestions()` checks `if (query.value.trim() !== term) return` before assigning results; `pickSuggestion()` sets `suppressSuggest = true` for `300 ms` so picking an item doesn't immediately re-open the dropdown.
- **XSS safety**: `Promises`/`Parallels` topic headings and `Location` map popup labels escape HTML special characters before rendering.

### Extension Guide

- **Adding a new study tool**:
  1. Add a `<q-select>` / placeholder entry and branch in `search()`, `selectItem()`, and (if applicable) `loadSuggestions()` in `ReferenceSearchView.vue`.
  2. Add its table name to `safeStudyTable()` or `safeFuzzyTable()` in `internal/db/fuzzy.go` and map its data file in `SearchStudyContentFallback()`.
  3. Add its ID to `searchToolIds` and `toolLabel` in `frontend/src/utils/toolMenu.ts` so it appears automatically in the Selection Action Bar and drawer.
- **Adding a new lexicon prefix**: Update `strongLexicon()` in `ReferenceSearchView.vue` with the prefix-to-module mapping.
