# Sequence of Events Surrounding the Parousia (`Parousia`)

A bilingual (**English / 中文**) interactive study guide mapping the **sequence of events surrounding the Parousia** (Premillennial & Post-tribulation framework, centered on 1 Cor 15:23–27, Pauline Epistles, and Revelation 20), with clickable Scripture reference chips throughout.

---

## User Guide

### What It Does
- **Structured Theological Overview**: Two expandable introductory blocks:
  - **The Return of Jesus (The Parousia)** — Jesus' Prayer, New Creation, and core Return passages.
  - **Witnesses Surrounding the Parousia Event** — One Thousand Years, God's Earthly Reign in the OT, Co-reigning with Humanity, Priestly Kingdom, Royal Priesthood, Adam Created to Rule, and Handed Over to the Saints.
- **Four-Stage Timeline (`q-timeline`)**:
  1. **Stage 1: Resurrection of Jesus** *(The Firstfruits)*
  2. **Prelude: Post-tribulation** *(The Great Tribulation & Before the Second Coming)*
  3. **Stage 2: The Parousia** *(Sudden Arrival, Resurrection of the Dead, Messianic Interregnum / Millennium)*
  4. **Stage 3: The End** *(General Resurrection, Final Judgment, Transformation & Renewal of Creation)*
- **Instant Bilingual Toggle**: Switch smoothly between **English** and **中文** in the top-right corner without losing your place.
- **Clickable Verse Chips**: Every Scripture chip resolves and opens directly in the **Bible** pane using your active translation.

### Step-by-Step Usage
1. Open **Parousia** from the **Left Drawer** or from a Tool Tab `+` menu.
2. Toggle **English** / **中文** at the top right (auto-selects based on your UI language or tab query).
3. Expand or collapse the introductory blocks as needed.
4. Scroll through the color-coded timeline stages and click any verse chip (e.g., `1 Cor 15:23`, `Rev 20:4-6`, `帖前 4:13-17`) to open the passage in the Bible pane.

### UI Differences Across Platforms
- **Desktop**: Centered reading column (`max-width: 860px`) with generous spacing for chips and timeline cards.
- **Web**: Identical layout and instant language switching.
- **Mobile**: Wrapping `q-chip` rows and single-column `q-timeline` flow comfortably on narrow screens without horizontal scrolling.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/teachings/ParousiaView.vue` | Static bilingual `eng` / `zh` `Page` data structures, expandable blocks, `q-timeline`, verse chip resolver |
| **Go RPC** | `app.go` | `ResolveReference(text)` |

### Entry Query Values
`startingLang()` checks `props.tab?.query` (case-insensitive):
- `'zh'` or `'parousia_zh'` → `'zh'`
- `'eng'` → `'eng'`
- Otherwise → `'eng'` if `store.settings.ui_language === 'eng'`, else `'zh'`

### Go RPC Method (`callGo<T>(...)`)
- `ResolveReference(text)` → `{ b?: number; c?: number; v?: number }` (opens `store.openInArea1(store.currentBible, hit.b, hit.c, hit.v || 1)`)

### Edge Cases & Maintenance Notes
- **Self-contained content**: Both English and Chinese datasets live directly in `ParousiaView.vue` (`eng: Page` and `zh: Page`), so the view works 100% offline with no external SQLite module required.
- **Extending content**: To add a section or verse chip, update both `eng` and `zh` objects in parallel and ensure every verse string is parseable by `ResolveReference`.
