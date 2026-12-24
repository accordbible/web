# Settings & Preferences

The **Settings** dialog (`SettingsDialog.vue`) lets you customize AccordBible's language, typography, colors, workspace toggles, default Bibles and study resources, cloud notes sync, smart search limits, web access tokens, remote AI agents, and keyboard shortcuts.

Changes preview **live** for appearance sliders, colors, Dark Mode, and interlinear sizing, and are **rolled back automatically** if you close the dialog or click **Cancel** without clicking **Save**.

---

## User Guide

Open Settings by clicking the **gear icon** (`settings`) in the top toolbar or pressing `Ctrl+K` / `Cmd+K` → `> Settings`.

### 1. Appearance

- **Language (`ui_language`)**: Switch between **English** (`eng`), **繁體中文** (`tc`), and **简体中文** (`sc`).
- **English Accent (`english_accent`)**: `american` or `british`.
- **Chinese Accent (`chinese_accent`)**: `mandarin` or `cantonese`.
- **Font Size (%) (`font_size`)**: `50%` – `200%` (step `5%`, default `100%`).
- **Line Height (`line_height`)**: `1.2` – `2.2` (step `0.1`, default `1.6`).
- **Reading Width (`max_reading_width`)**: `Full` (`0`) or `480px` – `1200px` (step `40px`).
- **Theme Colors**: `primary_color` (default `#827e67`), `secondary_color` (default `#b8b158`), `negative_color` (default `#ff384f`). Each has a text input and color-picker popover.
- **Highlight Category Labels (`highlight_labels`)**: Optional custom labels for each verse highlight color category.
- **Verse display limit (`verses_limit`)**: Maximum verses displayed at once (`1` – `50000`, default `2000`).

---

### 2. Toggle Features

| Toggle | Key | Purpose |
|---|---|---|
| **Dark Mode** | `dark_mode` | Dark UI and reading colors. |
| **Bible Grid** | `simple_bible_menu` | Three-step Book → Chapter → Verse grid picker (ideal for mobile). |
| **Bible Compare** | `compare_chapter_in_bible_area` | Opens Chapter Comparison in Area 1 instead of Area 2. |
| **Focus Button** | `show_focus_button` | Shows the draggable Focus / Minimal Mode floating button (default `true`). |
| **Swap Layout** | `layout_swap_button` | Shows the draggable Swap Layout floating button. |
| **Bible Menu** | `bible_select_button` | Shows the draggable Bible Menu floating button. |
| **Selection Bar** | `selection_action_bar` | Shows a quick action bar whenever text is selected. |
| **Hover Tooltip** | `hover_tooltip` | Shows a tooltip when resting the pointer on a word. |
| **In-Memory Search** | `cache_bible_search` | Caches recently searched Bibles and Morphology index in RAM for faster search. Disable to minimize memory use. |
| **AHGB Bibles** | `show_ahgb_bibles` | Shows `AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin` in the Left Drawer (default `true`). |
| **ARLXX Bibles** | `show_arlxx_bibles` | Shows `ARLXX`, `ARLXX-Int`, `ARLXX-Par` in the Left Drawer. |
| **ARLXX-a Bibles** | `show_arlxx_a_bibles` | Shows `ARLXX-a`, `ARLXX-Int-a`, `ARLXX-Par-a` in the Left Drawer. |
| **Note Markers** | `notes` | Displays markers beside verses with saved notes. |
| **Reverse Interlinear** | `reverse_interlinear` | Shows original word superscripts on translations (or English gloss superscripts on `AHGB`/`ARLXX`/`ARLXX-a`). |
| **Larger Interlinear** | `bigger_interlinear` | Renders reverse interlinear and mapped partner words inline at full size instead of superscript. |
| **Keep Audio** | `keep_audio_playing` | Parks `Audio`, `Podcast`, and `MultiTool` tabs off-screen so playback continues when switching tabs. |
| **Sync** | `sync` (`store.syncScrollEnabled`) | Syncs scrolling and verse selection between Area 1 and Area 2. |
| **Fullscreen** | `store.windowFullscreen` | Enters or exits fullscreen mode. |

---

### 3. Bible & Study Resources

- **Primary Bible** (`primary_bible`) & **Secondary Bible** (`secondary_bible`).
- **Verse Comparison**: `default` or `custom` (`verse_comparison_mode`, `verse_comparison_bibles`).
- **Chapter Comparison**: `default` or `custom` (`chapter_comparison_mode`, `chapter_comparison_bibles`).
- **Favorite Tool** (`favorite_tool`, default `'Xrefs'`): Controls the quick-launch button in the Desktop toolbar and Mobile footer bar.
- **Favorite commentaries** (`favorite_commentaries`): Choose up to `3`. Leave empty for the default set (AI, Cambridge, and Biblical Illustrator).
- **Hebrew Lexicon** (`hebrew_lexicon`) & **Greek Lexicon** (`greek_lexicon`).
- **Parallel / Discourse Translations**:
  - `opb_ot_trans1`, `opb_ot_trans2`, `opb_nt_trans1`, `opb_nt_trans2` (`AHGB-Par`)
  - `odb_ot_trans`, `odb_nt_trans` (`AHGB-Dis`)
  - `arlxx_par_trans1`, `arlxx_par_trans2` (`ARLXX-Par`)
  - `arlxx_par_a_trans1`, `arlxx_par_a_trans2` (`ARLXX-Par-a`)
- **Septuagint pairing** (`lxx_pair_min_conf`): Minimum match confidence (`30` – `97`, default `50`). Higher numbers highlight only closer Hebrew↔Greek pairs.
- **Mapped words** (`lxx_show_mapped_words`): Shows the mapped Hebrew or Septuagint word beside each word and marks unmapped words.

---

### 4. Cloud Notes Sync (Google Drive)

A helper caption directly under **Cloud Notes Sync** informs visitors that *"Notes are stored locally in your browser (never on the server), with optional automatic Google Drive sync across Desktop, Mobile, and Web."* (localized in English, 繁體中文, and 简体中文).

When Google Drive OAuth is configured on the server (or app):
- **Connect Google Drive** — Initiates OAuth connection and runs an initial sync.
- **Connected / Sync Now** — Manually triggers an immediate two-way note sync (in addition to automatic sync on load, 2s after edits, every 1 minute, and on tab focus).
- **Disconnect Google Drive** — Clears the Drive session and stops auto-sync.

If the server has **not** configured Google Drive OAuth, Settings displays *"Google Drive sync is not configured on this server."* Your notes still work offline inside browser `IndexedDB`.

---

### 5. Smart Searches

Adjust how many nearest results to retain for offline fuzzy and smart searches:
- **Similar articles** (`top_similar_entries`): `3` – `100` (default `20`).
- **Similar verses** (`top_similar_verses`): `5` – `200` (default `20`).

---

### 6. Web Access Tokens (Web Only)

Stored **only in your browser's `localStorage`** (never sent to server disk):
- **Custom Access Token** (`accordbible_web_custom_token`): Unlocks operator-protected custom resources.
- **Developer Access Token** (`accordbible_web_agent_token`): Unlocks server-side AI agents.

---

### 7. Bring Your Own Agents

Connect directly from your browser to your own unified remote agent server ([AccordBible Agents](https://github.com/accordbible/agents) on port `33378`, or [Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app) on port `9420`)—no Developer Access Token or API key required on the public web host:
- **Paste Pairing URI** + **Import URI**: Auto-fills URL and token from `agentapp://connect?url=...&token=...` and tests connectivity.
- **Remote Agent Server URL** (`remote_agent_url`): e.g. `http://192.168.1.x:33378` or `https://...`
- **Remote Agent Token (optional)** (`remote_agent_token`): Sent as `Authorization: Bearer <token>` and `?token=` on WebSocket `/events`.
- **Remote Workspace** (`remote_agent_workspace`): Workspace ID to target (auto-selects `accordbible` when blank).
- **Test & Load**: Verifies connection and populates available workspaces/CLIs; clearing the URL automatically resets connection status and switches back to built-in web server agents.

---

### 8. Keyboard Shortcuts

Displays all 12 customizable global shortcuts in a responsive 3-column grid (2 columns `<= 1020px`, 1 column `<= 860px`). Click any input box and press a new key (`a-z`, `0-9`, or `/ . , ; - = [ ] \ '`). Duplicate assignments show a warning toast. Click **Reset Defaults** to restore defaults (`settings.shortcuts = {}`).

---

### 9. Footer Actions

- **Rescan Data**: Refreshes discovered Bibles, commentaries, lexicons, and books (`store.rescanResources()`).
- **Reset All Preferences**: Calls `DefaultSettings`, preserves user data (`bookmarks`, `reading_history`, `verse_highlights`, `reading_plan_completed`, `google_client_id`, `google_client_secret`, `google_redirect_uri`, `multitool_custom_presets`), saves, and rescans.
- **Source code / Documentation**: Opens GitHub / localized docs links.
- **Cancel / Save**: Discards or persists changes.

---

### Platform Differences

| Feature | AccordBible Web | AccordBible Desktop | AccordBible Mobile |
|---|---|---|---|
| **Storage** | `localStorage` (`accordbible_web_settings_v1`) | `~/accordbible/accordbible.json` | App local config |
| **Access Tokens** | Browser `localStorage` (`custom` / `agent`) | `developer_data_token` | `developer_data_token` |
| **Google Drive OAuth** | Server-side Web client (`/auth/google/callback`) + `HttpOnly` cookie | Loopback `http://127.0.0.1:33355/auth` | Device OAuth config |
| **Audio / Module Management** | Managed by server operator | Download/delete in-app | Download/delete in-app |

---

## Developer Reference

### Primary File

- [SettingsDialog.vue](file:///Users/admin/dev/web/frontend/src/components/common/SettingsDialog.vue) — Two-column CSS grid (`.bm-settings-columns`, collapses to 1 column `<= 860px`), snapshot/rollback lifecycle, Google Drive status controls, token inputs, and shortcut remapper.

### Snapshot & Rollback Lifecycle

- When `store.settingsDialogOpen` becomes `true`:
  - `snapshot = JSON.parse(JSON.stringify(store.settings))`
  - `void refreshDriveStatus()` calls `GetGoogleDriveStatus`.
- While open, a `watch()` calls `store.applyTheme()` whenever `font_size`, `line_height`, `max_reading_width`, `primary_color`, `secondary_color`, `negative_color`, `dark_mode`, or `bigger_interlinear` changes.
- On **Cancel** or dialog dismiss (`onHide` when `saving === false`): `restore()` deep-copies `snapshot` back into `store.settings`, updates `syncScrollEnabled`, re-runs `setupSyncScrollForActiveTabs()`, and re-applies theme.
- On **Save** (`saveAndClose`): clamps `verses_limit`, `http_port`, and `lxx_pair_min_conf`, trims string fields, writes Web tokens via `setStoredCustomToken()` / `setStoredAgentToken()`, calls `store.saveSettings()`, calls `store.rescanResources()`, updates `snapshot`, and closes.

### RPCs Used by `SettingsDialog.vue`

| RPC | Purpose |
|---|---|
| `DefaultSettings` | Returns factory defaults for **Reset All Preferences**. |
| `SaveSettings` | Intercepted on Web by `wails.ts` to write `localStorage` and reconnect `/events` WS if `remote_agent_url` or `remote_agent_token` changed. |
| `RescanResources` | Re-discovers installed resources and returns updated `store.resources`. |
| `GetGoogleDriveStatus` | Returns `{ configured?: boolean; connected?: boolean }`. |
| `ConnectGoogleDrive` | Starts OAuth flow; returns `{ connected?: boolean; message?: string }`. |
| `SyncNotesNow` | Triggers immediate two-way note sync. |
| `DisconnectGoogleDrive` | Disconnects Google Drive OAuth session. |
| `VerifyDeveloperDataToken` | Validates developer data token (Desktop/legacy helper). |
| `ListBibleAudio` / `GetBibleAudioSize` / `DeleteBibleAudio` | Audio management modal helpers (returns `[]` on Web). |

### Keys Transmitted in `X-AccordBible-Settings` Header (Web)

Only these backend-relevant keys are encoded into the base64 `X-AccordBible-Settings` HTTP header on each RPC request in [wails.ts](file:///Users/admin/dev/web/frontend/src/bridge/wails.ts):
`ui_language`, `hebrew_lexicon`, `greek_lexicon`, `opb_ot_trans1`, `opb_ot_trans2`, `opb_nt_trans1`, `opb_nt_trans2`, `odb_ot_trans`, `odb_nt_trans`, `arlxx_par_trans1`, `arlxx_par_trans2`, `arlxx_par_a_trans1`, `arlxx_par_a_trans2`, `verses_limit`, `lxx_pair_min_conf`.

### Adding a New Setting

1. Add the default value in the Go backend's default settings struct/map (`DefaultSettings`).
2. Add the control in [SettingsDialog.vue](file:///Users/admin/dev/web/frontend/src/components/common/SettingsDialog.vue) bound to `store.settings.<key>`.
3. If the setting affects live CSS/theme preview, add it to the `watch()` list in `SettingsDialog.vue` and apply it in `store.applyTheme()`.
4. If the Go backend needs the value per-request on **Web**, add the key to `slim` inside `encodeSettingsHeader()` in [wails.ts](file:///Users/admin/dev/web/frontend/src/bridge/wails.ts).
5. If the key holds user data that should survive **Reset All Preferences**, add it to `keptOnReset` in `SettingsDialog.vue` (and `kept` in `ResetSettings` inside `wails.ts`).
