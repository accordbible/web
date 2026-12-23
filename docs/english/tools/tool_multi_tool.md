# Multi-Tool Workspace (`MultiTool`)

The **Multi-Tool** workspace lets you combine multiple Bible study tools side by side inside a single tabbed grid — for example, reading **Commentary**, **Cross-References**, **Chapter Summary**, and **Verse Notes** together in one synchronized view.

---

## User Guide

### What It Does
- **Composable Tool Grid**: Add any mix of supported study tools as independent panes arranged in **1 to 5 columns**.
- **Built-In & Custom Presets**: Start instantly with 8 curated layouts or save your own custom pane combinations for reuse.
- **Per-Pane Bible Sync**: Sync all panes to the active Bible passage with one click, or toggle sync individually per pane so one pane stays pinned while others follow along.
- **Pane Controls**: Change a pane's tool in place, reorder panes, collapse/expand, maximize a single pane to full width, or close it.

### Built-In Presets
| Preset | Columns | Panes |
| :--- | :---: | :--- |
| **Book Study** | 2 | Analysis, BookIndex |
| **Chapter Study** | 2 | Commentary, Treasury, Summary, ChapterIndex |
| **Verse Deep Dive** | 3 | Xrefs, Morphology, Indexes |
| **Passage Overview** | 2 | Xrefs, Indexes, Commentary, VerseNote |
| **Word & Topic Study** | 3 | Lexicons, Dictionaries, Verses |
| **Study & Notes** | 2 | Commentary, Notepad |
| **Word Study** | 2 | Morphology, VerseNote |
| **Topic Study** | 2 | Topics, Notepad |

### Step-by-Step Usage
1. Open **Multi-Tool** from the Left Drawer, a Tool Tab `+` menu, or a quick preset button (such as **Verse Deep Dive** in Verse Indexes).
2. Click the **Presets** (`bookmarks`) dropdown to pick a built-in or custom layout.
3. Click **Add Tool** (`add`) to append another pane, or change any pane's tool using the dropdown inside its header bar.
4. Use the toolbar **Columns** selector (`1`–`5`) and **Pane Height** multiplier (`0.5x`, `1x`, `1.5x`, `2x`, `2.5x`) to tune the grid density.
5. Click **Sync All with Bible** (`sync`) to push the current Bible passage to every pane with sync enabled.
6. Use per-pane header controls:
   - **Sync toggle** (`sync`) — Lock/unlock this pane from following Bible navigation.
   - **Refresh** (`refresh`) — Pull the current Bible passage into this pane once.
   - **Move Earlier / Move Later** (`chevron_left` / `chevron_right`) — Reorder panes.
   - **Maximize / Restore** (`fullscreen` / `fullscreen_exit`) — Expand this pane across the full grid width (`col-12`).
   - **Collapse / Expand** (`expand_less` / `expand_more`) — Fold/unfold the pane body.
   - **Close Pane** (`close`) — Remove the pane.
7. Click **Save Current as Preset** (`save`) to name and store your current layout under **Custom Presets**.

### UI Differences Across Platforms
- **Desktop**: Renders the exact configured column count (`1`–`5`) with horizontally scrollable headers for narrow panes.
- **Web**: Same responsive grid; custom presets and last layout persist via `store.saveSettings()`.
- **Mobile**: On viewports narrower than `768px`, the grid automatically collapses to **1 column** regardless of the saved column setting so every pane stays readable.

### Tips
- **Auto-sync defaults**: Passage-oriented tools (`Commentary`, `Morphology`, `Xrefs`, `Treasury`, `Summary`, `Indexes`, `Notes`/`BookNote`/`ChapterNote`/`VerseNote`/`Notepad`, `Podcast`, `Audio`, `Analysis`, `Timelines`, `BookIndex`, `ChapterIndex`, `CompareChapter`, `VerseComparison`) default to `sync: true`. Search/reference tools default to `sync: false`.
- **Save multiple workflows**: Custom presets store the column count and ordered list of tools, and appear directly inside the **Presets** menu with a delete button.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/MultiTool.vue` | Grid layout, built-in & custom presets, per-pane sync/reorder/collapse/maximize lifecycle, debounced persistence |
| **Tool Registry** | `frontend/src/utils/toolMenu.ts` | `paneToolOptions`, `isNoteToolId`, `noteTabPayload`, `toolLabel` |
| **Bible Options** | `frontend/src/utils/bibleOptions.ts` | `verseComparisonBibles` used when building `VerseComparison` pane queries |

### Supported Pane Components
- **Eagerly imported**: `CommentaryTool`, `CrossReferencesTool`, `VerseSearchView`
- **Lazily imported (`defineAsyncComponent`)**: `MorphologyTool`, `CompareChapterTool`, `ScopeIndexTool`, `ReferenceToolsView`, `ReferenceSearchView`, `NotesTool`, `StudyHubTool`, `WordStudyTool`, `ReadingPlanTool`, `MapTool`, `JourneyTool`, `FamilyTool`, `CollectionTool`, `NamesTool`, `AiChatView`

### State & Persistence (`store.settings`)
- `props.tab.workspace` — Per-tab saved layout `{ cols, panels }`.
- `store.settings.multitool_cols` — Last selected column count (`1`–`5`).
- `store.settings.multitool_height_scale` — Last selected height multiplier (`0.5`–`2.5`).
- `store.settings.multitool_last` — Fallback layout used when opening a fresh Multi-Tool tab without a preset query.
- `store.settings.multitool_custom_presets` — `Record<string, { cols: number; panels: string[] }>`.
- Panel height CSS uses `calc((100vh - 160px) * var(--bm-multi-scale, 1))` with `min-height: calc(220px * var(--bm-multi-scale, 1))`.

### Edge Cases & Maintenance Notes
- **Note scope mapping**: Legacy `'Notes'` strings in saved layouts are normalized to `'VerseNote'`. When copying passage state into a pane, `BookNote` zeroes `c` and `v`; `ChapterNote` zeroes `v`; `VerseNote` ensures `v >= 1`.
- **Pane ID uniqueness**: Child views receive `id: "${props.tab.id}__${paneId}"` so audio/event listeners can distinguish panes inside Multi-Tool tabs from standalone tabs.
- **Debounced persistence**: Deep changes to `panes` are debounced by 400 ms before calling `store.saveSettings()`.
- **Adding a new tool**: Add the tool ID to `paneToolOptions` and `toolLabel` in `toolMenu.ts`, add a `v-else-if` branch in `MultiTool.vue`, and add it to `followsBible` if it should auto-sync by default.
