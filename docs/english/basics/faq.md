# FAQ & Troubleshooting

Answers to common questions across **AccordBible Web**, **Desktop**, and **Mobile (Android & iOS)**.

---

## User Guide

### General & Platform Differences

#### Where are my settings, bookmarks, highlights, and notes stored?
- **AccordBible Web**: Stored privately in your browser—**never** written to the server disk:
  - Settings, tabs, bookmarks, highlights, and reading history: `localStorage` (`accordbible_web_settings_v1`).
  - Notes, Notepad, and topic notes: `IndexedDB` (`accordbible_notes_v1`).
  - Optional access tokens: `localStorage` (`accordbible_web_custom_token`, `accordbible_web_agent_token`).
  - Google Drive OAuth session: Encrypted `HttpOnly; SameSite=Lax` cookie (`accordbible_gdrive`).
- **AccordBible Desktop**: Stored in `~/accordbible/` (`accordbible.json`, `data/`, `data_custom/`, `notes/`).
- **AccordBible Mobile**:
  - **Android**: `filesDir/biblemate` on fresh installs, or `/storage/emulated/0/Documents/biblemate` if it already exists.
  - **iOS**: App **Documents** folder visible in Apple **Files** (**On My iPhone / iPad → AccordBible**).

#### Will clearing browser site data erase my Web notes and bookmarks?
Yes. On **AccordBible Web**, clearing site storage wipes `localStorage` and `IndexedDB`. To protect your notes:
- Use **Export Notes Zip** regularly for offline backups, **or**
- Connect **Google Drive** in **Settings → Cloud Notes Sync** (when configured by the server operator).

#### Does AccordBible work offline?
- **Desktop & Mobile**: Yes. Once libraries are downloaded, reading, tooltips, 30+ commentaries, cross-references, morphology, lexicons, dictionaries, maps, notes, and exports work 100% offline.
- **Web**: The app requires a connection to its web server for Scripture/commentary RPCs, while your preferences and notes persist in browser storage across reloads.

---

### Installation & Startup

#### macOS says "AccordBible.app cannot be opened because the developer cannot be verified"
On Desktop unsigned or ad-hoc signed builds, right-click (or Control-click) `AccordBible.app` in Finder, choose **Open**, and confirm (or run `xattr -cr /Applications/AccordBible.app` in Terminal).

#### I already have `~/accordbible/data/` from UniqueBible or another AccordBible app. Will Desktop re-download everything?
No. On first launch, Desktop scans existing files in `~/accordbible/data/` and records them in `~/accordbible/.installed_manifest.json` without re-downloading.

#### Why are there no "Download Audio" or "Manage Modules" actions in Web Settings?
On **AccordBible Web**, the core library is shared and read-only for visitors. Data modules and updates are managed by the server operator.

---

### Navigation, Audio & UI

#### Audio stops when I switch away from the Bible Audio or Podcast tab. How do I keep it playing?
Turn on **Settings → Toggle Features → Keep Audio** (`keep_audio_playing`). This parks `Audio`, `Podcast`, and `MultiTool` tabs off-screen instead of unmounting them.

#### My phone only shows one pane. Can I still use Split View or Tools?
Yes. Phones (`< 768px`) default to **Bible** view to maximize reading space, but the bottom footer bar lets you switch directly to **Split**, **Tools**, your **Favorite Tool**, or **More** (Left Drawer).

#### A keyboard shortcut isn't working. Why?
1. Global `Ctrl`/`Cmd` shortcuts are intentionally suppressed while any dialog (`.q-dialog`) is open.
2. Pressing `?` only opens the shortcuts dialog when focus is **outside** text inputs, textareas, selects, and `contenteditable` fields.
3. Check **Settings → Keyboard Shortcuts** to verify you haven't remapped it.

#### How do I exit Focus / Minimal Mode?
Click the floating circular **Minimal View / Full View** button (`FloatingMinimalButton`). If you hid it via **Settings → Focus Button**, press `Ctrl+K` / `Cmd+K` and run `> Focus Mode`.

---

### Search & AI Agents

#### How do I use AI Agents on a public AccordBible Web server?
You have two options in **Settings**:
1. **Developer Access Token** (`Web Access Tokens`): If the server operator gave you a token, enter it to unlock server-side agents.
2. **Bring Your Own Agents** (no token required): Enter your own `remote_agent_url` (and optional `remote_agent_token`). Your browser connects **directly** to your remote server (`POST /rpc/{method}` and WebSocket `/events`). See [Remote Agent Server Setup](../agents/remote_agent_server.md).

#### Why does Semantic Search say Ollama is unavailable?
Semantic search requires [Ollama](https://ollama.com/download) with the `paraphrase-multilingual` model pulled:
```bash
ollama pull paraphrase-multilingual
```
Ensure Ollama is running (and started with `OLLAMA_HOST=0.0.0.0:11434` if accessed over a LAN from Mobile).

#### Why is an AI CLI (`agy`, `claude`, `grok`, `codex`) disabled in AccordBible Agents?
On Desktop/remote servers, AccordBible only enables CLIs found in `PATH`, `~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, or `~/.nvm`. Install and sign in to the CLI in your terminal, then restart or reopen the Agents tab.

---

### Notes & Google Drive Sync

#### "Google Drive sync is not configured on this server." What does that mean?
On **AccordBible Web**, the server operator must configure Web OAuth credentials and the `/auth/google/callback` redirect URI. Until then, **your notes still work normally** in your browser's `IndexedDB`.

#### What happens if there is a Google Drive sync conflict?
AccordBible never silently overwrites conflicting edits. On Desktop, conflict copies are saved under `~/accordbible/agentic-workspace/notes/conflicts/` so you can review and merge both versions safely.

---

### Custom Resources

#### How do I add my own `.bible`, `.commentary`, or `.book` files?
- **Desktop**: Place them in the appropriate subfolder under `~/accordbible/data_custom/` (e.g., `bibles/` or `commentaries/`), then click **Settings → Rescan Data**.
- **Web**: Server operators place custom modules in the server's custom data directory; visitors authorized with a **Custom Access Token** (`X-AccordBible-Custom-Token`) can access them. See [Custom Resources](../integrations/custom_resources.md).

---

## Developer Reference

### Quick Diagnostics Checklist

| Symptom | Where to Check |
|---|---|
| Web settings not updating server queries | Inspect `X-AccordBible-Settings` header in `rpcFetch()` inside [wails.ts](file:///Users/admin/dev/web/frontend/src/bridge/wails.ts). Only backend-relevant keys are encoded (`ui_language`, lexicons, clause/discourse/LXX parallel translations, `verses_limit`, `lxx_pair_min_conf`). |
| Remote Agent Server failing to connect | Verify CORS headers allow `Authorization` and `Content-Type`, and check `WS /events` URL generation (`buildRemoteEventsWSUrl()` in [wails.ts](file:///Users/admin/dev/web/frontend/src/bridge/wails.ts)). Note that `https://` web pages require `https://` / `wss://` remote agent URLs to avoid mixed-content blocks. |
| Duplicate or wrong tab content after reload | Check `assignUniqueTabIds()` in [appStore.ts](file:///Users/admin/dev/web/frontend/src/stores/appStore.ts). Saved tabs with colliding IDs are reassigned sequentially. |
| WebSocket `/events` not opening | By design in `reconnectEventsWS()`, the WebSocket connects **only** when `remote_agent_url`, `agent_token`, `custom_token`, or `serverLocalOpenMode` is set. |
| `PrepareLibrary` / `ListBibleAudio` returning empty | Intentional in Web mode (`wails.ts` intercepts both and returns no-op responses). |
| Notes missing after switching browsers | Notes live per-origin in `IndexedDB` (`accordbible_notes_v1`, store `notes`) and do not sync across browsers unless Google Drive sync is connected. |
| Orphan Quasar tooltips stuck on screen | `App.vue` cleans these up in `onDocClickDismissTooltips()` and on tab/layout watcher ticks (60ms delay). |
