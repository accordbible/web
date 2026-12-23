# Family Tree & Relationship Graph (`Relationships`)

Explore biblical genealogy interactively: jump between **parents**, **spouses**, **children**, **siblings**, and **half-siblings**, view an interactive pan/zoom **Relationship Graph**, open a character's biography, or list every verse where that person appears.

---

## User Guide

### What It Does
- **Structured Family View**: Displays the selected person prominently in the center card with **Parents** above, **Spouse(s)** inside the card, **Children** below, and expandable sections for **Siblings**, **Half-Siblings (same father)**, and **Half-Siblings (same mother)**.
- **Interactive Relationship Graph**: Expand **Relationship Graph** to inspect a force-directed SVG network of the person's immediate family with directional labeled arrows, zoom/pan, and draggable nodes.
- **Direct Cross-Tool Navigation**: Jump to **Bible Characters** (`person` icon) for the biography article, or **Show All Verses** (`auto_stories` icon) to search every verse tagged with that person's `BP` ID.

### Step-by-Step Usage
1. Open **Relationships** from the **Left Drawer → Search & Reference**, from a Tool Tab `+` menu, or from **Bible Characters**.
2. Use the searchable **Person** dropdown in the top bar to pick any biblical character (or type a name to filter).
3. Click any relative's chip button to re-center the tree on that person immediately (color-coded by sex: blue for male, pink for female, adjusted for dark mode).
4. Expand **Siblings**, **Half-Siblings [same father]**, or **Half-Siblings [same mother]** as needed.
5. Expand **Relationship Graph** to explore the interactive SVG diagram:
   - **Click** a node to re-center the tree on that person.
   - **Drag** a non-center node to reposition it.
   - **Drag the background** to pan.
   - **Mouse wheel** to zoom (`0.45×` to `2.4×`).
6. Click the **person icon** to open **Characters**, or the **book icon** (`Show All Verses`) to open all matching verses in **Verses**.

### UI Differences Across Platforms
- **Desktop**: Centered max-width `720px` family card layout with smooth mouse-wheel zoom and pointer dragging on the SVG graph.
- **Web**: Same interactive UI and RPC queries.
- **Mobile**: Uses `touch-action: none` on the SVG graph for responsive touch panning/dragging; expansion items keep long sibling lists tidy on compact screens.

### Tips
- **Default person**: Opening **Relationships** without a query defaults to person ID `994`.
- **Deep linking**: Pass a `BP<id>` code (e.g., `BP994`), numeric ID, or name string as the tab query to jump directly to a person.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **Family UI** | `frontend/src/components/tools/FamilyTool.vue` | Person selector, family card layout, expansion groups, cross-tool launchers |
| **Graph UI** | `frontend/src/components/tools/RelationGraph.vue` | Force-directed SVG graph (`viewBox="0 0 720 360"`), pointer drag/pan, wheel zoom (`0.45`–`2.4`) |
| **Go RPCs** | `app.go` | `ListPeople()`, `GetFamilyGraph(personID)`, `GetScopePeopleGraph(book, chapter)`, `GetPeopleRelationships(query)` |

### Go RPC Methods (`callGo<T>(...)`)
- `ListPeople()` → `Person[]` (`{ id: number; name: string; sex: string; role?: string }`)
- `GetFamilyGraph(personID)` → `{ id, name, sex, parents[], spouses[], children[], siblings[], siblings_same_father[], siblings_same_mother[] }`

### Edge Cases & Maintenance Notes
- **Query persistence**: Selecting a person updates `props.tab.query` to `BP${id}` so sessions restore the exact character.
- **Name resolution order**: `resolveId()` checks `^(?:BP)?(\d+)$` first, then exact match, prefix match, and substring match against `ListPeople()`.
- **Center node pinning**: In `RelationGraph.vue`, the center node (`centerId`) stays fixed at `(360, 180)` during force layout and cannot be dragged off-center; clicking it still emits `select`.
- **Theme awareness**: Both `FamilyTool.vue` and `RelationGraph.vue` adapt node/button/halo/edge colors for `store.settings.dark_mode`.
