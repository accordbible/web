# 365-Day Bible Reading Plan (`ReadingPlan`)

Read through the entire Bible in a year with a structured **365-day reading schedule**, live progress percentage, consecutive-day streak tracking, a full 365-day grid overview, and one-click jumping to any passage.

---

## User Guide

### What It Does
- **Daily Readings**: Displays the Scripture passages assigned to each day (`Day 1` through `Day 365`), automatically defaulting to today's day of the year.
- **Progress & Streaks**: Tracks completed days, overall completion percentage, and your current consecutive-day reading streak.
- **One-Click Reading**: Open individual passages in the **Bible** pane, or load all of a day's readings together in a **Verses** tab.
- **365-Day Grid Overview**: Expand a compact numbered grid (`1`–`365`) showing completed days in green and the active day highlighted in primary color.

### Step-by-Step Usage
1. Open **Reading Plan** from the **Left Drawer → Search & Reference** or from a Tool Tab `+` menu.
2. The tool opens on today's day of the year (clamped to `1`–`365`).
3. Click **Read** (`open_in_new`) on any passage card to open it in the Bible pane, or click **Read All in Verses** (`auto_stories`) at the bottom to load the full day's reading together.
4. Check **Mark Day Complete** once finished. The progress bar, day count, and streak badge update immediately.
5. Navigate using:
   - **Previous Day** (`chevron_left`) / **Next Day** (`chevron_right`)
   - The searchable **Day selector** dropdown (type a day number such as `120`)
   - **Today** (`today`) — Jump back to today's day of the year
   - **Next Unread** (`fast_forward`) — Jump to the earliest incomplete day (`1`–`365`)
6. Expand **365-Day Overview** to see your year at a glance, jump directly to any day, or click **Reset Progress** to clear all checkmarks.

### UI Differences Across Platforms
- **Desktop**: Clean centered card list; progress saves automatically to `~/accordbible/accordbible.json` via `store.saveSettings()`.
- **Web**: Identical UI; progress persists with your app settings.
- **Mobile**: Touch-friendly `40px` numbered buttons wrap cleanly inside the **365-Day Overview** grid. Top toolbar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Streak grace rule**: If you haven't checked off *today* yet, your streak stays alive anchored to *yesterday* so you don't lose momentum before finishing today's reading.
- **Leap years**: Day 366 is clamped to **Day 365** automatically.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/ReadingPlanTool.vue` | Day picker, progress bar, streak computation, passage list, 365-day grid, reset action |
| **Static Data** | `internal/staticdata/staticdata.go`, `static_data.json` | Embedded `Readings` map (`day -> reference[]`) |
| **Reading Parser** | `internal/parser/reading.go`, `internal/parser/reading_test.go` | Parses day readings into `ReadingPassage` structs |
| **Go RPCs** | `app.go` | `GetReadingPlan()`, `GetReadingDay(day)` |

### Go RPC Methods (`callGo<T>(...)`)
- `GetReadingDay(day)` → `Passage[]` (`{ ref: string; b: number; c: number; v: number; chapter_only: boolean }`)
- `GetReadingPlan()` → full `map[string][]string` schedule

### Store & Persistence
- `store.settings.reading_plan_completed` — `number[]` of completed day numbers (kept sorted ascending).
- Updated via `store.saveSettings()`.

### Edge Cases & Maintenance Notes
- **Initial day override**: Passing a numeric `props.tab.query` between `1` and `365` opens directly on that day instead of `dayOfYear()`.
- **Read All formatting**: Chapter-only passages (`p.chapter_only === true`) are expanded to `${p.ref}:1-180` before joining with `'; '` for the `Verses` search view.
- **UI language reactivity**: Changing `store.settings.ui_language` reloads `GetReadingDay(day.value)` so localized book names update immediately.
