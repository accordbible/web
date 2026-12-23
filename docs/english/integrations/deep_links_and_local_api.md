# Deep Links (`accordbible://`) & HTTP API

Integrate AccordBible with external note-taking apps (Obsidian, Notion, Logseq), scripts, Alfred/Raycast workflows, browsers, or AI tools using URL deep links and the built-in triple-colon query REST API.

---

## 1. Deep Links (`accordbible://`, `biblemate://`, and Web Query URLs)

`internal/deeplink/deeplink.go` parses:
- `accordbible://?...` and `accordbible:?...`
- `biblemate://?...` and `biblemate:?...`
- Standard web query strings such as `https://accordbible.example.com/?bbt=NET&bb=43&bc=3&bv=16`

In **AccordBible Web**, `frontend/src/bridge/wails.ts` calls `ParseDeepLink(window.location.search)` during startup (`TakePendingDeepLink`) to apply the URL parameters directly in the browser.

### Supported Parameters

| Parameter | Type / Range | Meaning | Example |
| :--- | :--- | :--- | :--- |
| `bbt` | string | Primary Bible translation code | `bbt=NET` |
| `bb` | int (`>= 1`) | Book number (1–66+; defaults to `1` Genesis if passage set) | `bb=43` (John) |
| `bc` | int (`>= 0`) | Chapter number (`0` = Septuagint preface; defaults to `1`) | `bc=3` |
| `bv` | int (`>= 0`) | Verse number (`0` = inscription; defaults to `1`) | `bv=16` |
| `tbt` | string | Tool Bible translation code | `tbt=KJV` |
| `tb`, `tc`, `tv` | int | Tool passage book, chapter, verse (falls back to `bb`/`bc`/`bv` or `1`) | `tb=43&tc=3&tv=16` |
| `tool` | string | Tool pane to open (see aliases below) | `tool=Commentary` |
| `tq` | string | Tool query string | `tq=barnes:::John+3:16` |
| `l` | `1`, `2`, `3` | Layout (`1` = Bible, `2` = Both, `3` = Tools) | `l=2` |
| `lang` | `eng`, `tc`, `sc` | UI language | `lang=tc` |
| `d` | bool (`1`/`0`, `true`/`false`, `yes`/`no`, `on`/`off`) | Dark mode | `d=true` |
| `s` | bool | Sync Bible and Tool panes | `s=true` |
| `fs` | int (`50`–`200`) | Font size percentage | `fs=110` |
| `pc`, `sc`, `nc` | `#RRGGBB` | Primary, Secondary, and Negative theme hex colors | `pc=%23827e67` |

### Recognized `tool` Aliases
`ToolTitle()` strips spaces, underscores, and hyphens (case-insensitive) and maps aliases to internal tab titles:

- **Bible & Original Languages**: `bible`, `orb`/`ahgb` → `AHGB`, `oib`/`ohgbi`/`ahgbint` → `AHGB-Int`, `opb`/`ahgbpar` → `AHGB-Par`, `odb`/`ahgbdis` → `AHGB-Dis`, `olb`/`ahgblin` → `AHGB-Lin`, `morphology`, `comparechapter`
- **Study & Reference**: `commentary`, `xrefs`/`crossreference`/`crossreferences` → `Xrefs`, `treasury`/`tske` → `Treasury`, `verses`/`search` → `Verses`, `indexes`/`verseindexes` → `Indexes`, `bookindex`/`bookindexes` → `BookIndex`, `chapterindex`/`chapterindexes` → `ChapterIndex`, `summary`, `analysis`, `promises`, `parallels`, `books`
- **Dictionaries & Entities**: `lexicons`/`lexicon` → `Lexicons`, `dictionaries`, `encyclopedias`, `topics`, `characters`, `relationships`, `locations`, `names`
- **Media, Maps & Planning**: `audio`, `podcast`, `maps`/`map` → `Maps`, `chronology`, `timelines`/`timeline` → `Timelines`, `reading`/`readingplan` → `ReadingPlan`
- **Notes, Workspaces & Agents**: `notes`, `notepad`, `multitool`, `parousia`/`parousiazh` → `Parousia`, `agents`/`workspace`/`studio`/`chat`/`partner`/`agent` → `Agents`

### Examples

```text
accordbible://?bbt=NET&bb=43&bc=3&bv=16&tool=Commentary&tq=barnes:::John+3:16&l=2
https://accordbible.example.com/?bbt=CUV&bb=19&bc=23&bv=1&lang=tc&d=true&fs=115
```

---

## 2. HTTP REST API (`/api/data` & `/api`)

**AccordBible Web** serves the triple-colon query engine directly on its main HTTP listener (default `0.0.0.0:33377`). Both endpoints are protected by the per-IP rate limiter (`rate_limit_per_min`, default `240` requests/minute) and respect per-request `X-AccordBible-Custom-Token` / `?custom_token=` authorization and `X-AccordBible-Settings`.

### Endpoints

#### `GET /api/data?query=<expr>[&language=eng|tc|sc]`
Also accepts `q=` as an alias for `query=`. Returns HTTP `400` if `query` is empty.

Response (`application/json`):
```json
{
  "query": "verses:::NET:::John 3:16",
  "custom": false,
  "content": "(John 3:16) For this is the way God loved the world..."
}
```

#### `GET /api?q=<expr>[&language=eng|tc|sc]`
Also accepts `query=` as an alias for `q=`. Returns plain text (`text/plain; charset=utf-8`).

#### Quick Examples
```bash
# List all available query commands
curl -s "http://127.0.0.1:33377/api?q=.help"

# List installed Bibles, commentaries, lexicons, dictionaries, encyclopedias, and topics
curl -s "http://127.0.0.1:33377/api/data?query=.resources"

# Retrieve verses from a specific translation
curl -sG "http://127.0.0.1:33377/api/data" --data-urlencode "query=verses:::NET:::John 3:16; Rom 5:8"

# Include private data_custom resources (when token gating is enabled)
curl -sG "http://127.0.0.1:33377/api/data" \
  -H "X-AccordBible-Custom-Token: YOUR_TOKEN" \
  --data-urlencode "query=.resources"
```

---

## 3. Triple-Colon Query Engine Reference (`internal/api/query_engine.go`)

Queries follow the format:
```text
{keyword}:::{options}:::{query}
```
Options are comma-separated (e.g. `KJV,CUV` or `OT` or `NT` or book names/abbreviations) and can be omitted when marked with `*`.

### Reserved Commands
- `.help` — Returns the Markdown API help reference.
- `.resources` — Returns JSON containing `bibleListAbb`, `bibleList`, `commentaryListAbb`, `commentaryList`, `lexiconList`, `dictionaryListAbb`, `dictionaryList`, `encyclopediaListAbb`, `encyclopediaList`, `topicListAbb`, and `topicList`.

### Query Keywords

| Keyword (aliases) | Format | Example |
| :--- | :--- | :--- |
| `chapter` | `chapter:::{bible}*:::{chapter reference}` | `chapter:::John 3` |
| `comparechapter` | `comparechapter:::{bibles}*:::{chapter reference}` | `comparechapter:::KJV,CUV:::John 3` |
| `verses` (`bible`) | `verses:::{bibles}*:::{verse references}` | `verses:::John 3:16; Rom 5:8` |
| `search` | `search:::{bibles or books}*:::{words}` | `search:::NT:::grace` (runs Literal + Semantic) |
| `literal` | `literal:::{bibles or books}*:::{words}` | `literal:::KJV:::love` |
| `regex` | `regex:::{bibles or books}*:::{pattern}` | `regex:::Jesus.*?love` |
| `semantic` | `semantic:::{bibles or books}*:::{words}` | `semantic:::Jesus love` |
| `morphology` | `morphology:::{verse references}` | `morphology:::John 3:16` |
| `commentary` | `commentary:::{module}*:::{verse references}` | `commentary:::John 3:16` |
| `treasury` (`tske`) | `treasury:::{verse references}` | `treasury:::John 3:16` |
| `xrefs` (`crossreference`) | `xrefs:::{bible}*:::{verse references}` | `xrefs:::John 3:16` |
| `chronology` | `chronology:::{words}*` | `chronology:::70 AD` |
| `promises` | `promises:::{bible}*:::{entry}` | `promises:::1.1` |
| `parallels` | `parallels:::{bible}*:::{entry}` | `parallels:::1.1` |
| `topics` | `topics:::{entry}` | `topics:::NAV100` |
| `characters` | `characters:::{entry}` | `characters:::BP100` |
| `locations` | `locations:::{entry}` | `locations:::BL100` |
| `dictionaries` | `dictionaries:::{entry}` | `dictionaries:::EAS100` |
| `encyclopedias` | `encyclopedias:::{entry}` | `encyclopedias:::ISBE100` |
| `lexicons` (`lexicon`) | `lexicons:::{lexicon}*:::{entry}` | `lexicons:::H1` |

When no `:::` separator is present, the query defaults to `verses` using the active UI language's default Bible.

> **Desktop Note:** On the standalone desktop app, the Local HTTP API is opt-in (`enable_local_http_api: true` in `~/accordbible/accordbible.json`, default `127.0.0.1:33355`). In **AccordBible Web**, `/api` and `/api/data` are always active on the web server port (`33377`).
