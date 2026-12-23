# Custom Resources (`data_custom/`)

AccordBible automatically scans both the public library (`<data_root>/data/`) and the custom library (`<data_root>/data_custom/`) on startup. This lets you deploy private or user-supplied Bible translations, commentaries, reference books, clause databases, lexicons, and audio recordings alongside the standard public modules.

In **AccordBible Web**, access to `data_custom/` is automatically gated per request so public visitors never see private resources unless authorized.

---

## 1. Directory Layout & File Formats

Place custom files under the matching subdirectory inside `<data_root>/data_custom/` (by default `~/accordbible/data_custom/`, or `/data/accordbible/data_custom/` in Docker):

| Subdirectory | File / Format | Scanner Function (`internal/config/config.go`) | Notes |
| :--- | :--- | :--- | :--- |
| `data_custom/bibles/` | `*.bible` (SQLite) | `scanBibles` | Main folder overrides any same-named copy in `bibles/others/`. Title is read from `Details.Title`. |
| `data_custom/bibles/others/` | `*.bible` (SQLite) | `scanBibles` | Fallback location when the main file is missing or empty. |
| `data_custom/commentaries/` | `c<ABB>.commentary` (SQLite) | `scanCommentaries` | Leading single prefix character is stripped (`base[1:]`) to derive `<ABB>` (e.g. `cHenry.commentary` → `Henry`). Title comes from `CommentaryNames` or `Details.Title`. |
| `data_custom/clauses/` | `*.clause` (SQLite) | `scanExtMap` | Custom clause/discourse modules. |
| `data_custom/lexicons/` | `*.lexicon` (SQLite) | `scanExtMap` | Custom Hebrew/Greek or topical lexicons. |
| `data_custom/books/` | `*.book` (SQLite) + media | served via `/bookmedia/` | Custom reference books and embedded images/media. |
| `data_custom/audio/bibles/<MODULE>/default/` | `.mp3` / audio files | `scanAudio` | Served via `/audio/<MODULE>/...` when authorized. |

Zero-byte files are ignored by `scanBibles` and `scanCommentaries`.

> **Tip:** Public `data/podcast/` folders are scanned by `scanPodcasts` and served at `/podcast/<NAME>/...`.

---

## 2. Discovering New Resources

After copying files into `data_custom/`:
- Click **Settings → Rescan resources** (calls the `RescanResources` RPC), **or**
- Restart the AccordBible Web server.

Once scanned, authorized clients see the custom modules in:
- Bible, Commentary, Lexicon, Book, and Audio selectors
- `.resources` in Quick Search or the REST API (`/api/data?query=.resources`)

In AccordBible Web, `Manager.ForWebRequest(userSettings, customAuthorized)` shares the scanned resource maps in memory while enforcing per-request isolation for `customAuthorized`.

---

## 3. Syncing Private Resources from GitHub (`accordbible/data_custom`)

Self-hosters who have read access to a private `accordbible/data_custom` repository can configure a **read-only GitHub Personal Access Token (PAT)** (`Contents: Read-only`) on the server:

- **Config key:** `developer_data_token` in `accordbibleweb.json`
- **Env var:** `ACCORDBIBLE_DEVELOPER_DATA_TOKEN`

During startup sync (`internal/install/custom.go`):
1. `VerifyCustomAccess(ctx, token)` verifies repo access via `GET https://api.github.com/repos/accordbible/data_custom` (cached in memory for 5 minutes).
2. `RefreshCustomAudioCatalog()` fetches `custom_catalog.json` and caches it at `data_custom/.custom_catalog.json`.
3. `syncCustomData()` lists repository blobs under the `biblemate/data_custom/` prefix, checks free disk space (`pendingBytes*2 + maxArchive`), downloads/upgrades changed archives atomically, and updates `data_custom/.installed_manifest.json`.
4. When `sync_audio` is `true`, `AudioChoicesWithCustom()` includes private audio catalogs alongside public ones, respecting `audio_english_accent`, `audio_chinese_accent`, and `audio_modules`.

---

## 4. Access Control in AccordBible Web

Who can view or query `data_custom/` on a running AccordBible Web server?

| Server Configuration | Who Gets `customAuthorized = true` |
| :--- | :--- |
| **Local Open Mode** (`custom_access_token` and `developer_access_token` both empty) | Everyone reaching the server |
| **Token-Gated Mode** (either token is non-empty) | Requests presenting a valid `custom_access_token` **or** `developer_access_token` |

Clients can pass the custom access token in any of these ways:
- Header: `X-AccordBible-Custom-Token: <token>`
- Query string: `?custom_token=<token>` or `?token=<token>` (also accepted once on initial page load by `frontend/src/bridge/wails.ts`, which stores it in `localStorage`)

The token is verified in constant time (`crypto/subtle.ConstantTimeCompare`). Server-side `developer_data_token` is **never** sent to browsers and is explicitly cleared from incoming `X-AccordBible-Settings` headers.

> **Security Note:** `/bookmedia/` and `/audio/` routes check `isCustomAuthorized(r)` before serving files from `data_custom/`, so direct URL guessing cannot bypass token gating.
