# Bible Timelines (`Timelines`)

The **Bible Timelines** tool displays interactive, high-resolution historical timelines covering biblical history from Creation and the Patriarchs through the Gospels and the Early Church, with automatic mapping to the active Bible book and one-click PNG export.

---

## User Guide

### What It Does
- **Visual Era Navigation**: Browse period-by-period timeline diagrams served directly from your local library (`books/Timelines/`).
- **Book-Aware Opening**: Opening Timelines while reading a Bible book automatically jumps to the historical period matching that book (e.g., Genesis → Creation/Patriarchs, Daniel → Exile, Matthew–John → Gospel periods, Epistles → Early Church).
- **Fit Width vs. Actual Size**: Toggle between fitting the diagram to the pane width or viewing at full native resolution with horizontal/vertical scrolling.
- **PNG Export**: Save any timeline period as a `.png` image file.

### Step-by-Step Usage
1. Open **Timelines** from the **Left Drawer → Search & Reference** or from a Tool Tab `+` menu.
2. Use the **Previous** (`chevron_left`) / **Next** (`chevron_right`) buttons or the center period dropdown to jump between historical eras.
3. Toggle **Fit width** to zoom out to the full pane width, or turn it off to pan at full detail inside the scroll area.
4. Click the **image icon** (`Export image`) to export the currently displayed timeline file.

### UI Differences Across Platforms
- **Desktop**: Wide viewport displays crisp timeline graphics at full resolution; **Export image** calls `ExportTimeline` to save the file via the desktop export path.
- **Web**: Timeline assets are served over HTTP from `/timelines/<file>`. Toggle **Fit width** off on wide screens to inspect dense text labels comfortably.
- **Mobile**: Keep **Fit width** enabled for quick overview or turn it off and pinch/scroll horizontally to read small dates and event labels. The top toolbar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Follow along as you read**: Because Timelines tracks the active tab's book (`tab.b`), switching books in a synced Multi-Tool pane automatically advances the timeline to the matching era.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/ReferenceToolsView.vue` | Renders the `tab.title === 'Timelines'` toolbar, period selector, `Fit width` toggle, `<img>` viewer, and PNG export trigger |
| **Static Metadata** | `internal/staticdata/staticdata.go`, `static_data.json` | Embedded `BibleTimelines` map (`periodId -> [title, filename]`) |
| **Go RPCs** | `app.go` | `GetTimelines()` and `ExportTimeline(file)` |
| **Web Asset Route** | `web_server.go` | Serves `GET /timelines/<file>` safely from `<DataDir>/books/Timelines` |

### Go RPC Methods & HTTP Endpoints
- `GetTimelines()` → `Record<string, [title: string, file: string]>`
- `ExportTimeline(file)` → exports the timeline image and returns the saved path.
- `GET /timelines/<file>` → static file route served via `serveSafeFile(w, r, filepath.Join(app.cfg.DataDir, "books", "Timelines"), ...)`.

### Book-to-Period Mapping
`ReferenceToolsView.vue` defines a `bookTimeline: Record<number, number>` mapping canonical books 1–66 to timeline period IDs (for example: `1 → 0`, `2 → 4`, `3–6, 18 → 6`, `7–8 → 7`, `9–11, 13–14, 19–22 → 10`, `12, 29, 31 → 11`, `23, 28, 30, 32–33 → 12`, `24–27, 34–36 → 13`, `15, 17, 37–38 → 14`, `16, 39 → 15`, `40 → 20`, `41 → 21`, `42 → 22`, `43 → 23`, `44–66 → 19`).

### Edge Cases & Maintenance Notes
- **Underscore cleanup**: Period titles returned by `GetTimelines()` have underscores replaced with spaces before display (`replace(/_/g, ' ')`).
- **Missing files**: Timeline image files live outside the binary in `~/accordbible/data/books/Timelines/`. If the directory is missing, the `<img>` will fail to load even though period titles come from embedded `static_data.json`.
- **Single-book sync guard**: `timelineBook` ref prevents resetting `timelineIndex` when the user manually navigates between periods without changing `tab.b`.
