# Study Hub (`StudyHub`)

The **Study Hub** gathers your personal study artifacts into one unified four-section workspace: **Highlights**, **Notes & Tags**, **Memory Verses** (with spaced-repetition practice), and **Named Study Sessions** (one-click workspace snapshots).

---

## User Guide

### What It Does
1. **Highlights**: Browse, filter by category/color or keyword, hear aloud, jump to, or remove every highlighted verse across the Bible.
2. **Notes & Tags**: Search across all saved notes and filter by inline `#tags` (including Latin, numeric, underscore, and CJK characters).
3. **Memory Verses**: Practice memorizing bookmarked and highlighted verses using progressive word-hiding blanks, first-letter hints, audio pronunciation, and a built-in spaced-repetition scheduler (**Again / Good / Easy**).
4. **Sessions**: Save your currently open Bible tabs, Tool tabs, active tabs, layout mode, and sync scroll state as named study sessions to restore in one click.

### Step-by-Step Usage

#### 1. Highlights Hub
1. Open **Study Hub** from the Left Drawer or Tool Tab `+` menu and select **Highlights**.
2. Click any color category chip to filter by highlight category (or **All** to show everything).
3. Type in **Filter highlights…** to match by Bible reference or verse text.
4. Click a verse reference chip to open it in the Bible pane, click the **speaker icon** to pronounce it offline, or click `format_color_reset` to remove the highlight.

#### 2. Notes & Tags Hub
1. Switch to **Notes & Tags**.
2. Type a keyword or `#tag` in **Search all notes or #tags…** and press **Enter** (or click the search button).
3. Click any discovered tag chip in the **Tags** bar to toggle filtering by that tag.
4. Click a result card to open the corresponding Verse, Chapter, Book note, or Notepad editor.

#### 3. Memory Verses Practice
1. Switch to **Memory Verses** (populated automatically from your verse bookmarks and highlights; chapter-only bookmarks are excluded).
2. Use **Previous / Next** chevrons or **Shuffle** to step through cards.
3. Adjust the **Hide** slider (`0%` to `100%` in `20%` steps) to hide more words. At **80%+**, blanks switch to first-letter hints (e.g., `g___`).
4. Click any blank button to reveal that single word, or click **Reveal** / **Practice** to show or hide all blanks at once.
5. Rate recall with **Again** (resets streak, due now), **Good** (1d → 3d → 2× interval), or **Easy** (3d → 2.5× interval). Your streak and next review interval appear beside the buttons.

#### 4. Named Study Sessions
1. Switch to **Sessions**.
2. Enter a name (e.g., *Romans 8 Sermon*) or leave blank to default to your current reference, then click **Save Session**.
3. Click **Restore** on any saved card to restore all Bible tabs, Tool tabs, active tab IDs, layout, and sync-scroll state.
4. Click the trash icon to delete a session. Up to **30** most recent sessions are kept.

### UI Differences Across Platforms
- **Desktop**: Wide horizontal toolbar with quick switching between all four tabs; full TTS pronunciation for highlights and memory cards.
- **Web**: Uses the exact same UI. Highlights and bookmarks persist in settings, while **Memory SRS** (`bm_memory_srs`) and **Study Sessions** (`bm_study_sessions`) are stored locally in browser `localStorage`.
- **Mobile**: Cards stack cleanly inside `q-scroll-area` with tap-friendly blank reveal buttons. The top toggle bar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Inline tagging**: Add `#grace`, `#prayer`, or Chinese tags like `#信心` anywhere in your notes — Study Hub automatically extracts up to 8 unique tags per note card and surfaces up to 16 discovered tags as filter chips.
- **Deterministic blanks**: Memory word-hiding uses a deterministic hash per word index and length, so revealing a single word never reshuffles the rest of the card.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/StudyHubTool.vue` | All four sections (`highlights`, `notes`, `memory`, `sessions`), SRS scheduler, session snapshot/restore, highlight text hydration |
| **TTS Helper** | `frontend/src/utils/tts.ts` | `speakText(text, englishAccent, chineseAccent)` for highlights & memory cards |
| **Tool Helpers** | `frontend/src/utils/toolMenu.ts` | `noteTabPayload`, `toolLabel` for opening note hits in the right editor scope |
| **Store** | `frontend/src/stores/appStore.ts` | `settings.verse_highlights`, `settings.bookmarks`, `area1Tabs`, `area2Tabs`, `syncScrollEnabled`, `saveSettings()` |

### Entry Query Values
`props.tab.query` controls the initial active section:
- `'memory'` → Memory Verses
- `'notes'` → Notes & Tags
- `'sessions'` → Sessions
- *(anything else / empty)* → Highlights

### Local Storage Keys
| Key | Format | Purpose |
| :--- | :--- | :--- |
| `bm_memory_srs` | `Record<string, { streak: number; intervalDays: number; nextReview: number }>` | Spaced-repetition state keyed by `b.c.v` |
| `bm_study_sessions` | `SavedSession[]` (max 30 items) | Named workspace snapshots (`area1Tabs`, `area2Tabs`, `activeArea1Tab`, `activeArea2Tab`, `layout`, `sync`) |

### Go RPC Methods (`callGo<T>(...)`)
- `GetBibleChapterVerses(bible, b, c)` — Hydrates plain verse text for Highlights and Memory Verses (grouped by chapter for batching).
- `SearchNotes(query)` — Searches notes when `noteQuery` is non-empty.
- `ListAllNotes()` + `GetNote(b, c, v)` — Loads up to 60 recent notes when `noteQuery` is empty.

### Edge Cases & Maintenance Notes
- **Highlight key parsing**: `parseBCV()` accepts `.` or `_` separators (`/^(\d+)[._](\d+)[._](\d+)$/`).
- **Color swatches**: Supports named keys (`blue`, `green`, `pink`, `yellow`, `gold`) and palette keys (`hl1`–`hl4`).
- **SRS interval formula**:
  - `again`: `streak = 0`, `intervalDays = 0`
  - `good`: `streak += 1`; `1d` → `3d` → `round(max(3, prev) * 2)`
  - `easy`: `streak += 1`; `3d` → `round(max(4, prev) * 2.5)`
- **Bible change reactivity**: Switching `store.currentBible` clears `verseTextMap` and re-hydrates verse text automatically.
- **Session deduplication**: Saving a session with the same name replaces the older entry and moves the new snapshot to the top.
