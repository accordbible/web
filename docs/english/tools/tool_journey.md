# Journey Builder (`Journey`)

> **Web Platform Note:** On **AccordBible Web**, PNG journey exports (`SavePNG`) are rendered server-side via random-token temp files under `os.TempDir()` (automatically deleted after 15 minutes) and delivered as direct browser downloads instead of a native OS Save dialog.

The **Journey Builder** lets you create ordered, multi-stop biblical travel itineraries on an interactive **Leaflet + OpenStreetMap** map — complete with numbered pins, leg-by-leg and total straight-line distances, drag-and-drop reordering, one-click route reversal, clipboard itinerary export, and high-resolution `.png` exports with a printed legend.

---

## User Guide

### What It Does
- **Ordered Multi-Stop Routes**: Build custom journeys (e.g., *Abraham's Migration*, *The Exodus*, *Paul's Second Missionary Journey*) with numbered circular pins (`1`, `2`, `3`…) connected by a route line.
- **Chapter Import**: Pull all mapped places mentioned in your currently active Bible chapter directly into the journey with one click.
- **Live Distance Math**: Displays each leg's straight-line (Haversine) distance from the previous stop and the cumulative **total distance** in **km** or **miles**.
- **Flexible Editing**: Drag and drop stops to reorder, use Up/Down arrows, reverse the entire route, open any stop's **Locations** article, or remove stops.
- **Shareable Output**: Copy a formatted itinerary to the clipboard or export a labeled `.png` map with a full numbered legend.

### Step-by-Step Usage
1. **Open Journey**: Select **Journey** from the **Left Drawer → Search & Reference**, from **Chapter Indexes → Chapter Journey**, from **Verse Indexes → Journey**, or click the **route** icon in **Maps**.
2. **Name the Route**: Enter a **Journey title** in the top bar (also updates the tab caption and export filename).
3. **Add Stops**:
   - Type a place name or Bible passage in the input box, pick from autocomplete or press **Enter** / click **`+`** (`Add to the journey`).
   - Click **Add this chapter** (`menu_book` icon) to append every mapped place found in your currently active Bible chapter.
4. **Reorder & Refine**:
   - **Drag and drop** any row in the stop list, or click **Move up** (`arrow_upward`) / **Move down** (`arrow_downward`).
   - Click **Reverse the journey** (`swap_vert`) to invert the stop order.
   - Toggle **km** / **miles** (`mi`). Leg distances and the total update immediately.
   - Click **Article** (`article`) to view the place's background entry in **Locations**, or **`×`** to remove the stop.
5. **Copy or Export**:
   - Click **Copy itinerary** (`content_copy`) to copy numbered stops with leg distances and total straight-line distance.
   - Click **Export image** (`image`) to generate a `.png` map with numbered pins, place labels, route polyline, title, numbered legend, and total distance footer.

### UI Differences Across Platforms
- **Desktop**: Uses the local Go tile proxy (`/maptile/{z}/{x}/{y}.png`) with 7-day disk caching and saves exported PNGs via the desktop export path.
- **Web**: Identical Leaflet interface; PNG exports trigger direct browser downloads.
- **Mobile**: Compact controls and scrollable stop list (`168px` height); arrow buttons provide a reliable touch alternative to HTML5 drag-and-drop.

### Tips
- **Auto-persistence**: The journey's title, unit (`km` / `mi`), and ordered stop IDs are saved automatically inside the tab's query payload (`JSON`), so your route survives reloads and session restores.
- **Duplicate protection**: When adding places from a search or chapter, places already in the journey are skipped automatically.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/JourneyTool.vue` | Ordered `Stop[]`, drag-and-drop + arrow reordering, Haversine leg/total math, clipboard copy, canvas legend rendering, persistence |
| **Go Map Rendering** | `journey_map.go`, `internal/mapimg/render.go` | `RenderJourneyMap` (caps at 80 stops), `SavePNG` |
| **Tile Proxy & Cache** | `map_tiles.go` | `/maptile/{z}/{x}/{y}.png` proxy & 7-day cache |
| **Tests** | `map_places_test.go`, `map_tiles_test.go`, `internal/mapimg/render_test.go` | Place lookup, tile proxy, and route rendering unit tests |

### Go RPC Methods & HTTP Endpoints
- `ListMapPlaces()` → `Place[]`
- `SearchMapLocations(query)` → `Place[]`
- `RenderJourneyMap(stops)` → `{ png, width, height, pins: { x, y, n }[], tiles: boolean }` (caps at 80 stops)
- `SavePNG(fileName, dataURL)` → saved path
- `GET /maptile/{z}/{x}/{y}.png` → cached OSM tile PNG

### Tab Query Serialization Format
`props.tab.query` stores a JSON string (debounced 250 ms via `remember()`):
```json
{ "title": "Paul's Journey", "unit": "km", "ids": ["BL123", "BL456"] }
```
If `props.tab.query` is plain text (does not start with `{`), it is treated as a search query and passed to `SearchMapLocations`.

### Edge Cases & Maintenance Notes
- **Leaflet resizing**: Calls `map.invalidateSize()` on `onMounted` (+200 ms) and `onActivated` (+50 ms) for clean rendering inside tabs and Multi-Tool panes.
- **Offline export**: If OSM tiles cannot be fetched during export, `tiles` is `false`, the route/pins/legend still render on a `#f7f4ea` background, and the notification caption warns that map tiles were omitted.
- **Dark mode suggestions**: Includes a global `body.body--dark .bm-suggest` rule so the autocomplete dropdown stays legible in dark theme.
