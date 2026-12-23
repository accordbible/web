# Bible Maps (`Maps`)

> **Web Platform Note:** On **AccordBible Web**, PNG map exports (`SavePNG`) are rendered server-side via random-token temp files under `os.TempDir()` (automatically deleted after 15 minutes) and delivered as direct browser downloads instead of a native OS Save dialog.

**Bible Maps** is an interactive **Leaflet + OpenStreetMap** geography tool for plotting biblical places, searching by location name or Scripture reference, measuring straight-line distances, opening location background articles, exporting crisp `.png` maps, and launching the **Journey Builder** with your plotted places.

---

## User Guide

### What It Does
- **Interactive Place Search**: Plot individual places (e.g., `Jerusalem`, `Bethlehem`, `Corinth`), comma-separated lists, or all locations mentioned in a Bible passage (e.g., `Acts 16`, `Gen 12:1-9`).
- **Full Biblical Catalog**: Plot every mapped place in the database at once with one click.
- **Distance Calculator**: Measure straight-line (Haversine) distance between any two places in **km** or **miles**, with a blue connecting line drawn on the map.
- **Location Articles**: Click any marker pin or the **Article** button in the list to open that location's full reference entry in **Locations**.
- **Journey Handoff & PNG Export**: Transfer plotted places straight into **Journey**, or export a labeled `.png` image with map tiles and attribution.

### Step-by-Step Usage
1. **Open Maps**: Choose **Maps** from the **Left Drawer → Search & Reference**, from a Tool Tab `+` menu, or from **Chapter Indexes → Chapter Map**.
2. **Search & Plot**:
   - Type a place name or verse reference in the top search bar.
   - Select from the live autocomplete dropdown (shows matching places and Bible book names) or press **Enter** / click the **Search** icon (`Add to the map`).
   - Press **`Arrow Up`** or click the **history icon** to recall your last query.
3. **Toolbar Actions**:
   - **Show every mapped place** (`public`) — Load the entire location catalog onto the map.
   - **Clear markers** (`clear`) — Remove all plotted markers and clear From/To selections.
   - **Fit markers** (`center_focus_strong`) — Zoom and pan smoothly so all plotted markers fit in the viewport.
   - **Export image** (`image`) — Stitch OpenStreetMap tiles, pins, labels, and optional distance footer into a `.png` file.
   - **Draw a journey from these places** (`route`) — Open a new **Journey** tab pre-populated with all currently plotted place IDs.
4. **Measure Distance**:
   - Pick places in the **From** and **To** searchable dropdowns (or click rows in the bottom list to fill **From** then **To**).
   - Toggle **km** / **miles** (`mi`). The calculated distance appears next to the toggle and a blue polyline connects the two markers.
5. **Inspect Markers**:
   - Scroll the virtual list below the map (shows name, ID, and `lat, lng` coordinates).
   - Click a row to center the map on that marker, **Article** to open its entry in **Locations**, or **`×`** to remove it.

### UI Differences Across Platforms
- **Desktop**: Tiles are proxied and cached locally by the Go server (`/maptile/{z}/{x}/{y}.png`) with a proper User-Agent header so OpenStreetMap loads reliably inside WebView. PNG export writes to the desktop export path.
- **Web**: Same Leaflet map using `/maptile/{z}/{x}/{y}.png` caching. PNG exports download directly in the browser.
- **Mobile**: Responsive wrapping toolbar and `q-virtual-scroll` marker list (`120px` height) keep touch panning smooth even when hundreds of places are plotted.

### Tips
- **Clean labels on dense exports**: When exporting **40 or fewer** places, each pin's name is painted right next to it. When exporting **more than 40** places, a clean summary caption (`N places on this map`) is drawn at the bottom instead to avoid overlapping text.
- **Offline fallback**: If you are offline when exporting a PNG, the image is still generated with pins and route lines on a clean background (`tiles: false`), with a caption noting that map tiles were omitted.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/MapTool.vue` | Leaflet map, autocomplete suggestions, `q-virtual-scroll` list, Haversine distance calculator, canvas label compositing, export trigger |
| **Go Map Rendering** | `journey_map.go`, `internal/mapimg/render.go` | `RenderMapPicture`, `SavePNG`, server-side pin/route compositing |
| **Tile Proxy & Cache** | `map_tiles.go` | `/maptile/{z}/{x}/{y}.png` HTTP proxy with `AccordBible/1.0` User-Agent and 7-day disk cache (`<DataDir>/map-tiles/`) |
| **Tests** | `map_places_test.go`, `map_tiles_test.go`, `internal/mapimg/render_test.go` | Place lookup, tile parsing, and image rendering tests |

### Go RPC Methods & HTTP Endpoints
- `ListMapPlaces()` → `Place[]` (`{ id, name, lat, lng }`)
- `SearchMapLocations(query)` → `Place[]`
- `RenderMapPicture(places, fromId, toId)` → `{ png, width, height, pins: { x, y }[], tiles: boolean }` (caps at 1,200 places)
- `SavePNG(defaultName, dataURL)` → saved path (validates PNG signature `0x89`)
- `GET /maptile/{z}/{x}/{y}.png` → cached OSM PNG (`Cache-Control: public, max-age=604800`, 7-day TTL)

### Edge Cases & Maintenance Notes
- **Leaflet resizing**: Calls `map.invalidateSize()` on `onMounted` (+200 ms) and `onActivated` (+50 ms) so maps render properly inside tabbed panes and Multi-Tool grids.
- **Auto-plot `BL` pairs**: Searching two comma/semicolon-separated `BL`-prefixed location IDs automatically populates `fromId` and `toId` and draws the connecting line.
- **Stale tile fallback**: If OpenStreetMap cannot be reached, `mapTileBytes` serves expired cached tiles from disk if present before returning an error.
- **Default center**: Empty maps center on Jerusalem (`[31.777, 35.235]`, zoom `8`).
