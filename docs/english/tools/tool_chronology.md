# Bible Chronology (`Chronology`)

The **Bible Chronology** tool connects biblical narratives to absolute historical dates (**BCE / CE** and traditional chronology) in a searchable, filterable timeline with clickable Scripture references and export options.

---

## User Guide

### What It Does
- **Chronological Event Stream**: Displays biblical and ancient Near Eastern events in order using a clean vertical timeline (`q-timeline`).
- **Live Filtering**: Search instantly by year, event description, person, or Scripture reference.
- **Clickable References**: Any linked event reference opens the passage directly in the **Verses** tool using your active Bible translation.
- **Copy & Export**: Copy the filtered chronology to the clipboard or export it as **`.xlsx`** (Excel) or **`.txt`**.

### Step-by-Step Usage
1. Open **Chronology** from the **Left Drawer → Search & Reference** or from a Tool Tab `+` menu.
2. Type a keyword, year, name, or book (e.g., `Exodus`, `586`, `David`) in the **Filter year, event, or reference** box.
3. Click any highlighted Scripture reference button (`bm-chron-ref`) to open that passage in a new **Verses** tab.
4. Use the toolbar icons to export the currently filtered list:
   - **Copy** (`content_copy`) — Plain-text `year — event (reference)` lines to the clipboard.
   - **XLSX** (`table_chart`) — Spreadsheet with columns `Year`, `Event`, and `Reference`.
   - **TXT** (`download`) — Plain-text export file.

### UI Differences Across Platforms
- **Desktop**: Fast local filtering with native export paths for `.xlsx` and `.txt`.
- **Web**: Same UI and RPC filtering; exports download directly through the browser.
- **Mobile**: Single-column right-sided vertical timeline (`q-timeline side="right"`) fits narrow portrait screens cleanly. Toolbar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Filter before exporting**: Both **Copy** and **XLSX/TXT** export only the currently filtered events, making it easy to build focused study sheets for a single era or prophet.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/ReferenceToolsView.vue` | Renders the `tab.title === 'Chronology'` filter input, `q-timeline`, clickable refs, clipboard copy, and TXT/XLSX exports |
| **Static Data** | `internal/staticdata/staticdata.go`, `static_data.json` | Embedded `BibleEvents` slice (`{ year, event, reference, linked }`) |
| **Go RPCs** | `app.go` | `GetChronology(query)`, `ExportXLSX(...)`, `ExportTXT(...)` |
| **Tests** | `internal/api/chronology_test.go`, `internal/staticdata/chronology_test.go` | Chronology query and embedded dataset tests |

### Go RPC Methods (`callGo<T>(...)`)
- `GetChronology(filter)` → `BibleEvent[]` (`{ year, event, reference, linked }`)
- `ExportXLSX('Chronology', ['Year', 'Event', 'Reference'], rows, 'Chronology')` → saved path
- `ExportTXT('Chronology', body)` → saved path

### Edge Cases & Maintenance Notes
- **Case normalization**: `chronText(ev, key)` checks both lowercase (`ev.event`) and capitalized (`ev.Event`) keys for resilience across JSON serialization shapes.
- **Linked vs. unlinked references**: Only events with `ev.linked === true` render as clickable buttons that call `openRef()`; others render as plain text.
- **Translation resolution**: `openRef()` resolves the target Bible via `activeTranslation(store.currentBible, store.settings.primary_bible || 'NET', store.resources.bibles || [])`.
