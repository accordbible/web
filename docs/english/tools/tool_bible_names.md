# Bible Names & Meanings (`Names`)

Browse, search, cross-reference, copy, and export the **meaning of biblical names** — with localized sorting for English, Traditional Chinese, and Simplified Chinese, clickable cross-references (`See ...`), similar-name fallback search, and direct links into **Characters**, **Locations**, **Dictionaries**, and **Encyclopedias**.

---

## User Guide

### What It Does
- **Virtual-Scrolled Directory**: Quickly browse thousands of biblical names and their meanings with zero lag.
- **Live Filtering & Similar Names**: Filter by either name or meaning substring; if there's no exact match when you press **Enter**, AccordBible automatically searches for similar names.
- **Follow Cross-References**: Entries formatted as `See <Name>` are clickable links that jump straight to the referenced entry.
- **Context Menu Search**: Click any name badge chip to open that name directly in **Bible Characters**, **Bible Locations**, **Dictionaries**, or **Encyclopedias**.
- **Copy & Export**: Copy visible results to the clipboard or export as **`.xlsx`** (Excel) or **`.txt`**.

### Step-by-Step Usage
1. Open **Bible Names** from the **Left Drawer → Search & Reference** or from a Tool Tab `+` menu.
2. Type a name (e.g., `Isaac`, `Bethlehem`, `Peter`) or a meaning keyword (e.g., `laughter`, `house of bread`) in the top search bar.
3. Press **Enter** to save the query in recall history and trigger **Similar names** lookup if no exact filter match is found.
4. Use **Arrow Up** or the **history icon** to recall your last query.
5. Click a **name badge chip** (`badge`) to open the context menu:
   - **Search: Characters**
   - **Search: Locations**
   - **Search: Dictionaries**
   - **Search: Encyclopedias**
6. Click **`×`** on a row to temporarily remove an entry from the displayed list (useful when curating an export).
7. Click **XLSX** (`table_chart`), **Copy** (`content_copy`), or **TXT** (`download`) in the toolbar to export the currently shown rows.

### UI Differences Across Platforms
- **Desktop**: Wide single-row list with fast virtual scrolling (`52px` item height) and native `.xlsx`/`.txt` exports.
- **Web**: Identical UI; exports download directly through the browser.
- **Mobile**: Compact toolbar with `min-width: 100px` search input and full touch scrolling. Toolbar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Language-aware sorting**: Switching UI language (`eng`, `tc`, `sc`) automatically re-sorts the list using `en`, `zh-Hant`, or `zh-Hans` collation rules.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/NamesTool.vue` | Search bar, virtual scroll list, `See ...` link jumps, chip context menu, similar-names fallback, clipboard/TXT/XLSX export |
| **Static Data** | `internal/staticdata/names.go`, `internal/staticdata/staticdata.go` | Embedded `BibleNames` map with HTML prefix (`<b>...</b> - `) and `<Term>` stripping |
| **Go RPCs** | `app.go` | `GetBibleNames(query)`, `ListBibleNames()`, `SearchBibleNames(query)`, `ExportXLSX(...)`, `ExportTXT(...)` |
| **Tests** | `internal/staticdata/names_test.go` | Static Bible names parsing tests |

### Go RPC Methods (`callGo<T>(...)`)
- `GetBibleNames('')` → `Record<string, string>` (`name -> meaning`)
- `SearchBibleNames(query)` → `{ path: string; title: string }[]` (used when `filtered.length === 0`)
- `ExportXLSX('BibleNames', ['Name', 'Meaning'], rows, 'Bible Names')` → saved path
- `ExportTXT('BibleNames', body)` → saved path

### Edge Cases & Maintenance Notes
- **Cross-reference parsing**: `seeTarget(meaning)` matches `/^See (.+)$/`; clicking jumps by setting `query.value = target` and clearing any active `similar` results.
- **In-memory removal**: Clicking `×` filters the item from `names` (or `similar`) in component memory only; reloading restores the full dataset.
- **Semantic lookup fallback**: Similar-name lookup runs on explicit **Enter** (`remember()`), not on every keystroke, to avoid unnecessary backend calls.
