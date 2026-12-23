# Data, SQLite Pool, Exports & RPC Surface

This reference documents how **AccordBible Web** opens and queries SQLite modules, syncs libraries from GitHub, generates pure-Go exports, and exposes its RPC and REST APIs.

---

## 1. SQLite Connection Pool (`internal/db/pool.go`)

AccordBible uses the pure-Go **`modernc.org/sqlite`** driver (zero CGO).

- **`OpenReadOnly(path)`**: opens library databases with:
  ```text
  file:<path>?mode=ro&immutable=1&_pragma=query_only(ON)&_pragma=temp_store(MEMORY)
  ```
  - Pooled globally in `dbPool` by path with `SetMaxOpenConns(8)` and `SetMaxIdleConns(2)`.
  - Safe for high-concurrency read-only multi-tenant web traffic.
- **`OpenReadWrite(path)`**: opens writable databases with `busy_timeout(5000)` and `journal_mode(WAL)` (keyed as `rw:<path>`).
- **`CloseAll()`**: cleanly closes all pooled connections (called before library upgrades in `runStartupSync` and on graceful shutdown).
- **Custom `REGEXP` scalar function**: registered in `init()` using Go's `regexp.Compile` with an in-memory cache of up to 512 compiled patterns, enabling regex Bible searches directly in SQLite queries.

---

## 2. Library Layout & Data Sync (`internal/install/`)

Under `data_root` (default `~/accordbible`, Docker `/data/accordbible`):

- `data/` — public libraries (Bibles, commentaries, lexicons, clauses, `clauses_lxx`, reference books, `images.sqlite`, `audio/bibles/`, `podcast/`)
- `data_custom/` — optional private libraries (same structure; see [Custom Resources](../integrations/custom_resources.md))
- `biblemate/`, `bibles/`, `export/`, `images/`, `docs/`, `notes/` — agent workspace folders (see [AccordBible Agents](../agents/accordbible_agents.md))

### Startup Sync (`runStartupSync` in `main.go`)
Unless `--skip-sync` or `ACCORDBIBLE_SKIP_SYNC=true` is set, the server calls:
```go
install.Prepare(ctx, install.Request{
    UserDir:       app.cfg.UserDir,
    DataDir:       app.cfg.DataDir,
    CustomDir:     app.cfg.CustomDir,
    CustomToken:   webCfg.DeveloperDataToken,
    SelectiveMode: false,
    BeforeReplace: func() { db.CloseAll() },
})
```
- Tracks installed GitHub blob SHAs (single string or multi-part array) in `.installed_manifest.json` (`internal/install/manifest.go`) using atomic `.tmp` + rename writes.
- When `sync_audio` is `true`, calls `install.AudioChoicesWithCustom(...)` and deduplicates variants per module via `selectAudioChoicesForSync()`.
- Custom modules and private audio catalogs are synced from `accordbible/data_custom` only when `developer_data_token` passes `VerifyCustomAccess()`.

---

## 3. Pure-Go Exports (`internal/export/export.go`)

All document exports run in pure Go (no `pandoc` or LibreOffice required) and append the standard AccordBible watermark:

- **`SaveTXT(path, content)`**: plain text UTF-8 file.
- **`SaveDOCX(path, content)`**: builds a minimal OOXML `.docx` ZIP archive (`[Content_Types].xml`, `_rels/.rels`, `word/document.xml`) with bold headings and escaped XML text.
- **`SaveXLSX(path, headers, rows, sheetName)`**: uses `github.com/xuri/excelize/v2` with bold headers, wrapped cells, and a frozen top row.

In **AccordBible Web**, export RPCs (`ExportTXT`, `ExportMarkdown`, `ExportDOCX`, `ExportXLSX`, `ExportJourneyPNG`, `ExportTimeline`, `ExportWorkspaceFile`) write to a unique subdirectory under `webExportRoot`, return `/exports/<token>/<filename>` (auto-cleaned after **15 minutes**), and `frontend/src/bridge/wails.ts` automatically triggers a browser file download.

---

## 4. Major `App` RPC Method Groups (`app.go`)

All exported methods on `*App` are callable via `POST /rpc/<MethodName>` with a JSON array body (`[arg0, arg1, ...]`) or `{"args": [...]}`:

| Area | Representative RPC Methods |
| :--- | :--- |
| **Config & Discovery** | `GetSettings`, `DefaultSettings`, `RescanResources`, `GetResources`, `GetTranslations`, `GetHighlightPalette`, `GetBooksData` |
| **Deep Links** | `AcceptDeepLink`, `AcceptDeepLinkArgs`, `TakePendingDeepLink` |
| **Bible & Interlinear** | `GetBibleChapterHTML`, `GetBibleChapterVerses`, `GetBibleBookList`, `GetBibleChapterList`, `GetBibleVerseList`, `CompareVerse`, `GetReverseInterlinear`, `GetLXXHebrewPairs`, `GetLXXMappedVerse`, `GetLXXVerseAlign`, `GetStudyArticle`, `HasStudyArticle`, `GetBibleWordNote`, `GetParsingDescription` |
| **Search & Morphology** | `SearchBible`, `SearchBibleAll`, `GetMorphology`, `GetMorphologyBreakdown`, `GetTooltipData`, `ResolveReference`, `FindReferences` |
| **Word Lookup & TTS** | `LookupEnglishWord`, `LookupChineseWord`, `LookupOriginalWord`, `WarmOriginalLookup`, `GetWordStudy`, `SpeakEnglish`, `SpeakChinese`, `SpeakOriginal` |
| **Commentaries & Xrefs** | `CommentaryPassages`, `GetCommentary`, `GetCommentarySpan`, `GetXrefs`, `GetXrefsAll`, `GetCRBooks`, `GetTSKE`, `GetTreasury` |
| **Lexicons & Collections** | `GetLexiconEntry`, `ListLexiconTopics`, `SearchLexiconTopics`, `GetCollectionList`, `ListCollectionTopics`, `GetCollectionVerses`, `GetCollectionVersesAll` |
| **Dictionaries, Encyclopedias & EXLB** | `GetDictionaryEntry`, `SearchDictionary`, `ListDictionaryTitles`, `SearchDictionaryTitles`, `GetEncyclopediaEntry`, `SearchEncyclopedia`, `ListEncyclopediaTitles`, `SearchEncyclopediaTitles`, `GetEXLBEntry`, `SearchEXLB`, `ListEXLBTitles`, `SearchEXLBTitles`, `GetLocationPoints`, `GetLocationArticle` |
| **Maps, People, Indexes & Plans** | `ListMapPlaces`, `SearchMapLocations`, `GetLocations`, `ListPeople`, `GetScopePeopleGraph`, `GetFamilyGraph`, `ListBibleNames`, `SearchBibleNames`, `GetBibleNames`, `GetPeopleRelationships`, `GetScopeVocabulary`, `GetScopeIndex`, `GetScopeIndexSection`, `GetIndexes`, `GetIndexSection`, `GetVerseIndexSection`, `GetChapterCollections`, `GetVerseCollections`, `GetBookAnalysis`, `GetChapterSummary`, `GetOutlineChapters`, `GetOutlineChapter`, `ListReferenceBooks`, `GetBookChapters`, `SearchBook`, `GetBookContent`, `GetChronology`, `GetTimelines`, `GetReadingPlan`, `GetReadingDay` |
| **Audio, Podcasts & API** | `GetAudioFiles`, `GetPodcastFilesByBook`, `ExecuteAPIQuery` |
| **Notes (browser-local on Web)** | `GetNote`, `SaveNote`, `GetChapterNotesVerses`, `HasBookNote`, `GetNotepad`, `SaveNotepad`, `ListTopicNotes`, `GetTopicNote`, `SaveTopicNote`, `DeleteTopicNote`, `LinkNoteHTML`, `SearchNotes`, `ListAllNotes`, `ExportNotesZip`, `ImportNotesArchive` |
| **Exports & Utilities** | `GetChapterExport`, `ExportTXT`, `ExportMarkdown`, `ExportDOCX`, `ExportXLSX`, `ExportTimeline`, `EncodeQR`, `PrintHTML`, `CheckAppUpdate` |
| **Agents & Workspace (token-gated)** | `GetMCPTools`, `StreamAIChat`, `CancelAIChat`, `GetWorkspaceBackends`, `GetAgentBackends`, `GetAgentCatalog`, `ClearAgentSession`, `RunAgentLookup`, `StreamWorkspacePrompt`, `ListWorkspaceFiles`, `ReadWorkspaceFile`, `ReadAgentFileLink`, `ResolveAgentLink`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `RevealWorkspaceFile`, `ExportWorkspaceFile` |

> In AccordBible Web, `SaveSettings`/`ResetSettings` are handled in browser `localStorage`, note RPCs are intercepted by `frontend/src/bridge/notesIdb.ts` (`IndexedDB`), and `serverManagedMethods` (module install/delete, server token management, server-side Google Drive connect) return HTTP `403`.

---

## 5. REST Query Engine (`internal/api/query_engine.go`)

Both `GET /api/data?query=...` (JSON) and `GET /api?q=...` (plain text) execute `api.Engine.Execute(query, lang, customAuthorized)`. See [Deep Links & HTTP API](../integrations/deep_links_and_local_api.md) for the full keyword table and examples.
