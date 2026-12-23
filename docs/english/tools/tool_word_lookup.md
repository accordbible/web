# Word Lookup & Offline Pronunciation (TTS)

AccordBible includes a built-in, completely offline **English, Chinese, Hebrew & Greek Word Lookup** popup with integrated **offline Text-to-Speech (TTS)** pronunciation. Highlight any word or phrase in either the **Bible Area** or the **Tool Area** to view definitions, glosses, morphological parsing, phonetic transcriptions, examples, synonyms, and hear it spoken in your preferred accent.

---

## Dictionaries Included & Data Sources

| Database File | Datasets & Sources | Features |
|---|---|---|
| `~/accordbible/data/lookup/english.sqlite` | **[Open English WordNet (OEWN) Plus](https://en-word.net/)** (`CC BY 4.0`) + **[AccordBible Bible Names](https://github.com/accordbible/bible-names)** (Simplified Chinese via [OpenCC](https://github.com/BYVoid/OpenCC)) | WordNet definitions, examples, synonyms, inflected-form lemmatization (`took` / `taken` → `take`), **plus 3,079 Biblical Names** (English, Traditional & Simplified Chinese, `<heb>`/`<grk>` lexeme, transliteration, etymological meaning, occurrence count, clickable first occurrence, Lexicon/People/Locations links, and curated aliases) |
| `~/accordbible/data/lookup/chinese.sqlite` | **[MOEDict (萌典)](https://github.com/g0v/moedict-data)** (`Taiwan MOE Revised Mandarin Dictionary`) + **[CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)** (`CC BY-SA 4.0`) | Traditional & Simplified Chinese support, Pinyin & Zhuyin readings, Chinese-to-Chinese & Chinese-to-English definitions, examples, and clickable related entries (also surfaces matching Biblical Names from `english.sqlite`) |
| `~/accordbible/data/morphology.sqlite` & `morphologyLXX.sqlite` | **Core AccordBible Morphology (MT, NT & LXX)** | Instant offline **Hebrew & Greek** lookup with `<heb>`/`<grk>` rendering: normalizes Greek polytonic accents/breathings/final-sigma and Hebrew cantillation/niqqud, automatically peels 1–2 Hebrew inseparable prefixes (e.g. `בְּאֵידְכֶם` → `בְּ` + `אֵידְכֶם`), merges NT + LXX (including LXX Chinese glosses), displays lexeme, transliteration, IPA pronunciation, glosses, morphological parsing, occurrence count, and clickable Strong's/Lexical chips (`G444`, `H343`, `E73484`, etc.) |

> [!TIP]
> Both SQLite databases are synced automatically when you run **Settings → Check for library updates** (or can be placed manually into `~/accordbible/data/lookup/` followed by **Settings → Rescan Data**).

---

## How to Use

1. **Look Up a Word:**
   - Highlight an English, Chinese, Hebrew, or Greek word/phrase in the **Bible Area** or **Tool Area** (if text is selected in both panes, the **Bible Area** takes priority).
   - Click **Lookup** (`abc`) in the **Selection Bar** popup (enabled by default; toggle in **Settings → Toggle Features → Selection Bar**), **or** press **`Ctrl+E`** (Windows/Linux) / **`Cmd+E`** (macOS).
   - The **Selection Bar** provides compact icon-only actions in order: **Share** *(mobile native share)*, **Copy**, **Lookup** (`abc`), **Search Bible**, **Search Tools** (**Parallels → Lexicons**), **Verse Note** (auto-appends to the exact selected verse's note and opens the editor), **Quote in Agents** (tagged with the exact selected verse), and **Close**.
2. **Explore & Listen inside the Popup:**
   - Language (English, Chinese, Hebrew, or Greek) is detected automatically from the script.
   - Click any **synonym**, **related word**, **Strong's / Lexical ID chip** (opens **Lexicons**), or **Word Study** button (opens the full **Original Word Study** sheet with translation breakdown, MT↔LXX equivalents, book distribution, morphology breakdown, and DOCX/TXT export), and use the **Back** button to retrace your lookup history.
   - Type directly into the popup's **search bar** to look up any additional word without closing the popup.
   - Click the **Bible (`menu_book`)** button in the popup header to immediately search the Bible for the current lookup word (preserving your remembered book selection).
   - Click the **Search Tools (`construction`)** button next to it to open a menu of Search Tools (**Parallels** through **Lexicons**) and search the current lookup word directly in the chosen tool.
   - Click the **Speaker** button to hear the word pronounced offline.

---

## Accent Preferences

In **Settings**, you can choose your preferred accents (used by Word Lookup and other speech features):

| Setting | Options | Default |
|---|---|---|
| **English Accent** | `American` (`en-US`), `British` (`en-GB`) | `American` |
| **Chinese Accent** | `Mandarin` (`zh-CN`), `Cantonese` (`zh-HK`) | `Mandarin` |

---

## Offline TTS Setup by Platform

### macOS

- **Works out of the box** using macOS's built-in `say` command — no extra software required.
- Automatically picks appropriate system voices:
  - **American English**: Samantha, Ava, Allison, Alex, etc. (`en_US`)
  - **British English**: Daniel, Serena, Kate, Oliver, etc. (`en_GB`)
  - **Mandarin**: Tingting, Meijia, Li-mu, etc. (`zh_CN` / `zh_TW`)
  - **Cantonese**: Sinji (`zh_HK`)
  - **Hebrew**: Carmit (`he_IL`) *(cantillation marks are stripped automatically for clean pronunciation)*
  - **Greek**: Melina (`el_GR`) *(polytonic accents/breathings are normalized to monotonic for clean pronunciation)*
- **Adding higher-quality or missing voices**: Open **System Settings → Accessibility → Spoken Content → System Voice → Manage Voices…** and download Enhanced/Premium voices for English (US/UK), Mandarin, Cantonese (Hong Kong), Hebrew, or Greek.
- *(Optional)* If you install Piper or Sherpa-ONNX binaries + models in `~/accordbible/data/tts/`, AccordBible will prefer them automatically.

---

### Windows

- **Works out of the box** using Windows OneCore voices through WebView2 (`speechSynthesis`) — no extra software required.
- **Adding missing accents**: Open **Windows Settings → Time & language → Speech → Manage voices → Add voices** and install:
  - **English (United States)** / **English (United Kingdom)**
  - **Chinese (Simplified, China)** for Mandarin
  - **Chinese (Traditional, Hong Kong SAR)** for Cantonese
  - **Hebrew (Israel)** (`he-IL`) and **Greek (Greece)** (`el-GR`)
- *(Optional)* If you install `piper.exe` or `sherpa-onnx-offline-tts.exe` alongside `.onnx` models in `~/accordbible/data/tts/`, AccordBible will prefer those neural voices automatically.

---

### Linux (Ubuntu / Debian / Arch / etc.)

On Linux, AccordBible supports high-quality neural offline TTS via **Piper** (English & Mandarin) and **Sherpa-ONNX** (Cantonese), with automatic fallback to `espeak-ng` / `espeak` / `spd-say`.

#### 1. Voice Models Directory (`~/accordbible/data/tts/`) — Downloaded Automatically on Demand

You do **not** need to download the voice models manually. On Linux, whenever you click the **Speaker** button and the model for your selected accent is not yet installed (and the corresponding `piper` or `sherpa-onnx-offline-tts` binary is available), AccordBible **downloads the model automatically on demand** into `~/accordbible/data/tts/` with a live progress notification, then immediately plays the pronunciation:

| Accent | Engine | Files Downloaded into `~/accordbible/data/tts/` |
|---|---|---|
| **American English** | Piper | `en_US-lessac-high.onnx` + `en_US-lessac-high.onnx.json` |
| **British English** | Piper | `en_GB-cori-high.onnx` + `en_GB-cori-high.onnx.json` |
| **Mandarin** | Piper | `zh_CN-huayan-medium.onnx` + `zh_CN-huayan-medium.onnx.json` |
| **Cantonese** | Sherpa-ONNX | `vits-cantonese-hf-xiaomaiiwn/` (`vits-cantonese-hf-xiaomaiiwn.onnx`, `tokens.txt`, `lexicon.txt`, `rule.fst`) |
| **Hebrew** | Piper | `he_IL-saspeech-medium.onnx` + `he_IL-saspeech-medium.onnx.json` |
| **Greek** | Piper | `el_GR-rapunzelina-medium.onnx` + `el_GR-rapunzelina-medium.onnx.json` |

*(You can also pre-install models manually into `~/accordbible/data/tts/`, `~/.local/share/piper`, `~/.local/share/piper-voices`, `~/.local/share/sherpa-onnx`, or `/usr/share/piper-voices`.)*

#### 2. Installing `piper` (English & Mandarin)

> [!WARNING]
> Do **not** run `sudo apt install piper` on Ubuntu/Debian — that package is the `libratbag` gaming-mouse configurator (`/usr/bin/piper`), not Piper TTS!

**Option A — Prebuilt Linux binary (recommended, no Python needed):**
```bash
mkdir -p ~/accordbible/data/tts ~/.local/bin
# For x86_64 (Intel/AMD); use piper_linux_aarch64.tar.gz for ARM64
curl -L https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_linux_x86_64.tar.gz \
  | tar -xz -C ~/accordbible/data/tts/
ln -sf ~/accordbible/data/tts/piper/piper ~/.local/bin/piper
```
*(Keep the accompanying `.so` libraries and `espeak-ng-data/` inside `~/accordbible/data/tts/piper/`.)*

**Option B — Python `pip`:**
```bash
pip install --user piper-tts
# Or inside a virtual environment, then symlink so GUI launches find it:
# pip install piper-tts
# mkdir -p ~/.local/bin && ln -sf "$(which piper)" ~/.local/bin/piper
```

Verify it is the real Piper TTS binary:
```bash
piper --help
# Should list: -m FILE --model FILE  path to onnx model file
```

#### 3. Installing `sherpa-onnx-offline-tts` (Cantonese)

**Option A — Python `pip` (easiest):**
```bash
pip install --user sherpa-onnx sherpa-onnx-bin
```
If you install inside a Python virtual environment (for example `~/ai`), symlink `sherpa-onnx-offline-tts` into `~/.local/bin/` so desktop GUI launches (which do not source `~/.bashrc`) can find it:
```bash
pip install sherpa-onnx sherpa-onnx-bin
mkdir -p ~/.local/bin
ln -sf "$(which sherpa-onnx-offline-tts)" ~/.local/bin/sherpa-onnx-offline-tts
```

**Option B — Prebuilt Linux binary:**
Download the latest Linux release tarball from [k2-fsa/sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases), extract it (e.g., to `~/accordbible/data/tts/sherpa-onnx/`), and symlink `bin/sherpa-onnx-offline-tts` into `~/.local/bin/sherpa-onnx-offline-tts`.

Verify it is installed:
```bash
which sherpa-onnx-offline-tts
```

#### 4. Lightweight Fallback (`espeak-ng`)

If Piper or Sherpa-ONNX is not installed, AccordBible falls back automatically to `espeak-ng` (or `espeak` / `spd-say`):
```bash
sudo apt install espeak-ng
```

---

### Mobile (Android & iOS — AccordBible Mobile)

- **Works out of the box** using native OS Text-to-Speech — no extra `.onnx` model downloads or storage space required.
- **Android**: Open **Settings → System → Languages & input → Text-to-speech output** (Speech Recognition & Synthesis from Google) and download offline voice data for English (US/UK), Chinese (Mandarin), Cantonese (Hong Kong), Hebrew (`he-IL`), and Greek (`el-GR`) if a voice doesn't play offline.
- **iOS**: Open **Settings → Accessibility → Spoken Content → Voices** and download voices for English (US/UK), Mandarin, Cantonese (Hong Kong), Hebrew, and Greek.

---

## Troubleshooting

### 1. Linux voices sound robotic (`espeak`) even after downloading models

Check these five common causes in order:

1. **macOS `__MACOSX/` metadata folder inside `~/accordbible/data/tts/`**
   - Extracting `.zip` archives created on macOS can produce a `__MACOSX/` directory with tiny `._*.onnx` stub files.
   - **Fix**: Delete the metadata folder and ensure you are on the latest AccordBible build:
     ```bash
     rm -rf ~/accordbible/data/tts/__MACOSX
     ```
2. **Ubuntu's `/usr/bin/piper` gaming-mouse app shadows Piper TTS**
   - Running `piper --model ...` fails with `Unknown option --model`.
   - **Fix**: Install Piper TTS to `~/.local/bin/piper` or `~/accordbible/data/tts/piper/piper` (AccordBible checks these paths first and verifies `--help` supports `--model`).
3. **Wrong Sherpa-ONNX executable (`sherpa-onnx` vs `sherpa-onnx-offline-tts`)**
   - The binary named `sherpa-onnx` is for speech-to-text (ASR). Cantonese TTS requires **`sherpa-onnx-offline-tts`**.
   - **Fix**: Locate `sherpa-onnx-offline-tts` in the same `bin/` directory and symlink it to `~/.local/bin/sherpa-onnx-offline-tts`.
4. **Desktop launcher doesn't load `~/.bashrc` `PATH`**
   - Works when launched from a terminal, but falls back to `espeak` when launched from the application menu.
   - **Fix**: Symlink both `piper` and `sherpa-onnx-offline-tts` into `~/.local/bin/` (AccordBible explicitly checks `~/.local/bin/` even if it is not in the GUI `PATH`).
5. **Missing companion model files**
   - Every Piper `.onnx` file requires its matching `.onnx.json` config file in the same directory.
   - Sherpa-ONNX Cantonese requires `vits-cantonese-hf-xiaomaiiwn.onnx`, `tokens.txt`, `lexicon.txt`, and `rule.fst` inside the same model folder.

#### Quick Linux Diagnostic Commands

Run these in a terminal to verify your binaries and models independently of AccordBible:

```bash
# 1. Verify binaries
which -a piper sherpa-onnx-offline-tts
piper --help 2>&1 | head -n 10

# 2. Verify model files (ensure no __MACOSX folder exists)
ls -lh ~/accordbible/data/tts/
ls -lh ~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/

# 3. Test Piper directly (English / Mandarin)
echo "grace" | piper --model ~/accordbible/data/tts/en_US-lessac-high.onnx --output_file /tmp/test_en.wav && ls -lh /tmp/test_en.wav
echo "恩典" | piper --model ~/accordbible/data/tts/zh_CN-huayan-medium.onnx --output_file /tmp/test_zh.wav && ls -lh /tmp/test_zh.wav

# 4. Test Sherpa-ONNX directly (Cantonese)
sherpa-onnx-offline-tts \
  --vits-model=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/vits-cantonese-hf-xiaomaiiwn.onnx \
  --vits-tokens=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/tokens.txt \
  --vits-lexicon=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/lexicon.txt \
  --tts-rule-fsts=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/rule.fst \
  --output-filename=/tmp/test_yue.wav \
  "恩典" && ls -lh /tmp/test_yue.wav
```

### 2. "Word not found" or empty lookup results

- Verify that `english.sqlite` and `chinese.sqlite` are present in `~/accordbible/data/lookup/`.
- Open **Settings → Check for library updates** to download them, or click **Rescan Data** after placing them manually.

### 3. Wrong accent or no audio on macOS / Windows / Mobile

- Check **Settings → English Accent** (`American` / `British`) and **Chinese Accent** (`Mandarin` / `Cantonese`) and click **Save**.
- Ensure the corresponding system voice pack (e.g., `en-GB` for British or `zh-HK` for Cantonese) is downloaded in your OS accessibility/speech settings.


---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **Popup UI** | `frontend/src/components/common/EnglishLookupPopup.vue` | Floating tooltip card rendering English (`WordNet` + `BibleNames`), Chinese (`MOEDict` + `CC-CEDICT` + `BibleNames`), and Original (`Hebrew`/`Greek` morphology + prefixes), header actions, TTS trigger, and cross-tool links |
| **Lookup Composable** | `frontend/src/composables/useEnglishLookup.ts` | Reactive `englishLookupState`, script detection (`en` / `zh` / `orig`), history stack (max 20 entries), race-safe request sequence counter (`lookupSeq`), anchor placement via `placeTooltip` |
| **TTS Helper** | `frontend/src/utils/tts.ts` | `isHebrewText`, `isGreekText`, `isChineseText`, `isLocalTTSAllowed()`, `isNativeTTSAllowed()`, `speakText(...)` |
| **Go Lookup RPCs** | `app.go` | `LookupEnglishWord`, `LookupChineseWord`, `LookupOriginalWord`, `WarmOriginalLookup`, `SpeakEnglish`, `SpeakChinese`, `SpeakOriginal`, plus `SpeakEnglishWAVOnly`, `SpeakChineseWAVOnly`, `SpeakOriginalWAVOnly` |
| **Web TTS Routing** | `web_server.go` | `ttsAccessMode(r)` enforces 3-tier TTS policy by host/client origin (`ttsModeLoopback`, `ttsModeLAN`, `ttsModeRemote`) |
| **Go DB Layer** | `internal/db/wordnet.go`, `internal/db/chinese_dict.go`, `internal/db/original_lookup.go`, `internal/db/word_study.go` | SQLite queries for OEWN + Bible Names, MOEDict + CC-CEDICT, Hebrew/Greek morphology + prefix peeling |
| **Go TTS Engine** | `internal/tts/tts.go`, `internal/tts/download.go` | macOS `say`, Piper TTS (with `--model` flag verification against `/usr/bin/piper`), Sherpa-ONNX Cantonese, `espeak-ng` fallback, on-demand Linux model downloader |
| **Tests** | `internal/db/wordnet_test.go`, `internal/db/original_lookup_test.go`, `internal/tts/tts_test.go` | Dictionary lookup, morphology normalization, and TTS engine tests |

### Reactive State (`englishLookupState`)
Defined in `frontend/src/composables/useEnglishLookup.ts`:
- `visible`, `placed`, `loading` — Visibility and positioning lifecycle flags.
- `mode`: `'en' | 'zh' | 'orig'` — Automatically selected from script detection (`orig` checked first, then `zh`, else `en`).
- `query`, `history` (`string[]`, capped at last 20 entries) — Current lookup term and Back button history stack.
- `result`: `WordNetLookupResult | null` (`entries[]`, `bibleNames[]`, `missing?`)
- `zhResult`: `ChineseLookupResult | null` (`moedict[]`, `cedict[]`, `bibleNames[]`, `missing?`)
- `origResult`: `OriginalLookupResult | null` (`language`, `prefixes[]`, `entries[]`, `missing?`)
- `top`, `left` — Viewport-clamped coordinates computed by `placeTooltip(...)`.

### Go RPC Methods (`callGo<T>(...)`)
- `LookupEnglishWord(word)` → `WordNetLookupResult`
- `LookupChineseWord(word)` → `ChineseLookupResult`
- `LookupOriginalWord(word)` → `OriginalLookupResult`
- `WarmOriginalLookup()` → pre-warms original-language lookup index
- `SpeakEnglish(text, accent)` / `SpeakChinese(text, accent)` / `SpeakOriginal(text, lang)` → `tts.SpeakResult` (and `*WAVOnly` variants used automatically for LAN `192.x.x.x` web clients)

### AccordBible Web TTS Routing Policy (3-Tier)
To avoid unnecessary server WAV bandwidth on public deployments and prevent host-speaker (`say` / `spd-say`) playback when remote clients click the speaker icon, both `frontend/src/utils/tts.ts` and `web_server.go` (`ttsAccessMode(r)`) enforce:

| Access Origin | TTS Fallback Chain | Server Host Speaker (`native`)? | Server WAV Traffic? |
| :--- | :--- | :---: | :---: |
| **`localhost` / `127.0.0.1` / `::1`** | `wav` → `native` → `web` | Allowed | Local only |
| **LAN `192.x.x.x`** | `wav` → `web` *(routed to `Speak*WAVOnly`)* | **Never** | LAN only |
| **Public / non-local host** | `web` only *(Browser Web Speech API)* | **Never** | **Never** *(frontend skips RPC; server returns `mode: "web"`)* |

### Data Files & Paths
- `~/accordbible/data/lookup/english.sqlite` — Open English WordNet (OEWN) Plus + AccordBible Bible Names (3,079 names).
- `~/accordbible/data/lookup/chinese.sqlite` — MOEDict (萌典) + CC-CEDICT.
- `~/accordbible/data/morphology.sqlite` & `morphologyLXX.sqlite` — Core MT, NT, and LXX morphology tables.
- `~/accordbible/data/tts/` — Downloaded Piper (`.onnx` + `.onnx.json`) and Sherpa-ONNX (`vits-cantonese-hf-xiaomaiiwn/`) voice models on Linux.

### Platform Behavior & Edge Cases
- **Race condition protection**: Every call to `lookupEnglishWord()` increments `lookupSeq`; stale responses resolving after a newer lookup or `hideEnglishLookup()` are discarded.
- **Hidden macOS archive metadata**: `isHiddenOrMacOSMeta()` in `internal/tts/tts.go` ignores `__MACOSX/` and `._*` stub files when scanning voice model directories.
- **Linux `/usr/bin/piper` shadowing**: `isPiperTTSBinary(path)` checks `--help` output for `--model` so Ubuntu's `libratbag` gaming-mouse `piper` binary is skipped.
- **Cantonese voice selection**: Requires `sherpa-onnx-offline-tts` (not ASR `sherpa-onnx`), with all four files (`vits-cantonese-hf-xiaomaiiwn.onnx`, `tokens.txt`, `lexicon.txt`, `rule.fst`) present in the same directory.
- **Missing database grace**: When any SQLite file is absent, the RPC returns `missing: true` and the popup displays a targeted installation warning (while still displaying matching `bibleNames` entries if available).
- **Bible & Tool chaining**: Header buttons jump directly to **Search Bible** (`menu_book`) or any **Search Tools** entry (`construction`), and chips inside entries link directly to **Lexicons**, **Word Study**, **People**, **Locations**, and **First Occurrence**.
