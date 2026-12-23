# Bible Audio & Podcast (`Audio`, `Podcast`)

Listen to Scripture chapters, word-by-word Hebrew/Greek/Septuagint pronunciation, and Bible overview podcasts—served locally by AccordBible's built-in media server with shared playback rate, A–B segment looping, sleep timer, and background mini-player.

---

## User Guide

### Bible Audio (`Audio`)
1. **Open Bible Audio**: Select **Bible Audio** from the Left Drawer, Tool Tab `+` menu, or **Chapter Indexes / Verse Indexes → Quick Bar**.
2. **Choose Version & Passage**:
   - Use the searchable audio version dropdown (includes installed audio packs plus `AHB`, `AGNT`, `ARLXX-word`, and `ARLXX-a-word`).
   - Pick Book, Chapter, and Verse from the toolbar dropdowns, or step with **Previous / Next**.
   - If the selected Bible's audio is not yet installed, AccordBible prompts to download it with an exact size and free-space check.
3. **Play Tracks**: Click any verse row to play/pause. Word-by-word sets (such as `BHS5`, `OGNT`, `ARLXX-word`, `ARLXX-a-word`) display a word count and clip progress badge (`1 / N`), playing every word sequentially for the verse.
4. **Controls**:
   - **Playback Speed**: Built-in speed menu on the audio control (`0.5×`, `0.75×`, `1×`, `1.25×`, `1.5×`, `1.75×`, `2×`), persisted in `settings.media_rate` and shared across Bible Audio, Podcast, and word tooltips.
   - **A–B Segment Loop**: Tap once to mark start (**A**), tap again to mark end (**B**) and loop that segment, tap a third time to clear.
   - **Sleep Timer (`bedtime`)**: `Off`, `15 min`, `30 min`, `60 min`, or `End of track`.
   - **Loop (`loop_audio`)**: Loops the chapter when enabled; otherwise auto-advances to the next chapter.
5. **Custom Audio**: Place your own `.mp3` / `.m4a` / `.wav` folders under `~/accordbible/data_custom/audio/`.

### Bible Podcast (`Podcast`)
- Plays classic `.m3u` playlists and audio files from `~/accordbible/data/podcast/`.
- Supports **Chapter 0 (`Overview`)** book introductions alongside numbered chapter episodes.
- Controls: Book & Episode dropdowns, **Previous / Next**, playback speed (`media_rate`), **A–B Loop**, **Sleep Timer**, and **Loop Podcast (`loop_podcast`)**.

### Background Playback & Mini Audio Bar (`keep_audio_playing`)
- When **Keep Audio** (`settings.keep_audio_playing`) is enabled, switching away from the Audio/Podcast tab keeps playback running and displays the floating **Mini Audio Bar** (`MiniAudioBar.vue`) at the bottom of the screen.
- Mini Audio Bar controls: **Play/Pause**, **-10s**, **+10s**, current time / duration, **Speed** (`1×`, `1.25×`, `1.5×`, `0.75×`), **A–B Loop**, **Sleep Timer**, and **Stop & Close**.
- Starting any other `<audio>` element automatically pauses the previous one (enforced globally by `audioPlayback.ts`).

### Platform Notes (Desktop, Web & Mobile)
- **Desktop**: Audio streams from the local HTTP media server (`store.mediaBaseURL`); floating mini-bar sits at `bottom: 62px`.
- **Web**: Streams from the web server's `/audio/...` and `/podcast/...` routes using the exact same `ReferenceToolsView.vue` and `MiniAudioBar.vue` components.
- **Mobile**: Compact tight-field toolbar dropdowns (`.bm-tight-field`, hidden in minimal mode via `.bm-minimal-hide`), touch-friendly track list, and persistent floating mini-player when switching tabs.

---

## Developer Reference

### Frontend Architecture
- **Player Component**: [ReferenceToolsView.vue](file:///Users/admin/dev/web/frontend/src/components/tools/ReferenceToolsView.vue) (branches `tab.title === 'Audio'` and `tab.title === 'Podcast'`)
- **Floating Mini-Player**: [MiniAudioBar.vue](file:///Users/admin/dev/web/frontend/src/components/common/MiniAudioBar.vue)
  - Visible only when `settings.keep_audio_playing` is true, an `<audio>` element is connected and not dismissed, and the user is not already viewing Audio/Podcast directly (unless `settings.layout === 1`).
  - Attaches capture-phase listeners on `document` for `play`, `pause`, `ended`, and `timeupdate`.
- **Composables**:
  - [audioPlayback.ts](file:///Users/admin/dev/web/frontend/src/composables/audioPlayback.ts): `bindAudioPlayer`, `unbindAudioPlayer`, `claimAudioPlayer`, `isAudioOwner`, `resolveAudioSrc` — single-active-player ownership plus global `play` event guard pausing any other `<audio>`.
  - [audioExtras.ts](file:///Users/admin/dev/web/frontend/src/composables/audioExtras.ts): reactive `abLoop` and `sleepTimer` singletons, `toggleABLoop`, `clearABLoop`, `setSleepTimer`, `clearSleepTimer`, `shouldStopAtTrackEnd`, `ensureAudioExtraHooks`.
  - [audioRate.ts](file:///Users/admin/dev/web/frontend/src/composables/audioRate.ts): `audioRates = [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]`, `seedAudioRate`, `currentAudioRate`, `applyAudioRate`, `attachAudioRateMenu` (injects a custom `.bm-speed-btn` overlay menu onto native `<audio>` controls).
  - [useAudioDownload.ts](file:///Users/admin/dev/web/frontend/src/composables/useAudioDownload.ts): `promptAudioDownload(target, resolveFromBible)` — resolves label, estimates download & required free bytes, checks offline errors, shows confirmation dialog, and invokes `store.askAudio(label)`.
- **Store State (`useAppStore`)**:
  - `resources.audio`, `resources.podcasts`, `resources.bible_names`
  - `settings.media_rate`, `settings.loop_audio`, `settings.loop_podcast`, `settings.keep_audio_playing`, `settings.layout`
  - `syncScrollEnabled`, `activeArea1Tab`, `activeArea2Tab`

### Go RPC Methods ([app.go](file:///Users/admin/dev/web/app.go))
- `func (a *App) GetAudioFiles(version string, b, c int) []AudioTrack`
  - Handles word-only modes (`ARLXX-word` → `ARLXX`, `ARLXX-a-word` → `ARLXX-a`).
  - Resolves original-reader aliases (`AHGB`, `AHB`/`BHS5`, `AGNT`/`OGNT`, `ARLXX`/`LXX`, `ARLXX-a`/`LXX-a`, `ABT-LXX-literal`).
  - Maps 1 Esdras chapter numbers via `db.StoredEsdrasChapter(biblePath, b, c)`.
  - Loads verse HTML text from the matching Bible DB for display alongside each track.
- `func (a *App) GetPodcastFilesByBook(b int) []AudioTrack`
  - Finds book folder via `podcastFolderForBook`, parses first `*.m3u` playlist if present, reconciles against disk files via `resolvePlaylistFiles`, sorts by `(Verse, Label)`.
- `func (a *App) ResolveBibleAudioLabel(bible string) string`
- `func (a *App) EstimateBibleAudio(label string) install.AudioEstimate`
- `func (a *App) GetBibleBookList(bible string) []int` / `GetBibleChapterList(bible string, b int) []int`

### Playlist & File-Sorting Logic ([playlist.go](file:///Users/admin/dev/web/playlist.go))
- **Playlist parsing** (`splitPlaylist`): Normalizes `\r\n`, `\r`, and `\t` to `\n`, skips empty lines and `#` comments, takes `filepath.Base`.
- **Reconciliation** (`resolvePlaylistFiles`): Preserves `.m3u` order, substitutes an on-disk file for the same chapter when a listed filename is missing, appends chapters omitted from the playlist, and ignores duplicate recordings of already-covered chapters.
- **Audio selection** (`chapterAudioSelectionMode`):
  - Excludes `lex_*` pronunciation files from chapter playback.
  - Matches verse recordings (`..._<b>_<c>_<v>.(mp3|m4a|wav)`) or word clips (`..._<b>_<c>_<v>_<seq>.(mp3|m4a|wav)`).
  - Sorts numerically by `(verse, seq)` and groups word clips into `AudioTrack.Clips`.
- **Podcast parsing** (`parsePodcastFile`): Maps `overview` files without a chapter number to verse `0`, single-chapter books without a chapter number to verse `1`, and special-cases the misnumbered `1_Samuel_10_Jonathan_and_David_s_Covenant.mp3` file to chapter `20`.
- **URL escaping** (`mediaURL`): Joins `mediaBaseURL` with `url.PathEscape` for each segment.

### Edge Cases & Maintenance
- If `abLoop` is active and the user changes audio source, `ensureAudioExtraHooks` automatically clears the loop.
- When `sleepTimer` is set to `'end'`, `onTrackEnded` calls `shouldStopAtTrackEnd()`, which stops playback and resets the timer before advancing to the next clip or chapter.
- Note: `MiniAudioBar.vue`'s quick-cycle button cycles `[1, 1.25, 1.5, 0.75]`, while the full `<audio>` speed menu in `audioRate.ts` offers all 7 rates (`0.5×`–`2×`).
