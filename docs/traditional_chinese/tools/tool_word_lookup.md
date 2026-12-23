# 詞彙查詢與離線發音（Word Lookup & TTS）

同心聖經 內建完全離線的**英文、中文、希伯來文與希臘文詞彙查詢**彈出視窗，並整合**離線文字轉語音（TTS）發音**功能。只需在**聖經區**或**工具區**選取任何英文、中文、希伯來文或希臘文詞彙，即可查看釋義、形態學解析、音標／拼音、例句、同義詞，並以您偏好的口音朗讀。

---

## 內建離線辭典與資料來源

| 資料庫檔案 | 資料來源與授權 | 功能特色 |
|---|---|---|
| `~/accordbible/data/lookup/english.sqlite` | **[Open English WordNet (OEWN) Plus](https://en-word.net/)**（`CC BY 4.0`）＋ **[AccordBible Bible Names](https://github.com/accordbible/bible-names)**（簡體中文經 [OpenCC](https://github.com/BYVoid/OpenCC) 轉換） | WordNet 釋義、例句、同義詞、詞形還原（`took`／`taken` → `take`），**並整合 3,079 筆聖經專名**（英文、繁體／簡體中文、`<heb>`／`<grk>` 原詞、音譯、詞源含義、出現次數、可點擊首次出現經文、詞典／人物／地點連結與別名參照） |
| `~/accordbible/data/lookup/chinese.sqlite` | **[萌典（MOEDict）](https://github.com/g0v/moedict-data)**（教育部重編國語辭典修訂本）＋ **[CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)**（`CC BY-SA 4.0`） | 支援繁體與簡體中文、漢語拼音與注音讀音、中中與中英釋義、例句及相關詞彙跳轉（同時顯示 `english.sqlite` 中符合的聖經專名） |
| `~/accordbible/data/morphology.sqlite` 與 `morphologyLXX.sqlite` | **核心聖經形態學資料庫（MT、NT 與 LXX）** | 離線**希伯來文與希臘文**詞彙查詢，並以 `<heb>`／`<grk>` 標籤渲染：自動正規化希臘文多調重音／氣息號／詞尾 σ 與希伯來文吟誦符號／元音，自動拆解 1–2 個希伯來文不可分前綴（如 `בְּאֵידְכֶם` → `בְּ` + `אֵידְכֶם`），合併 NT 與 LXX（含 LXX 中文釋義），顯示原形、音譯、IPA 音標、釋義、形態學解析、出現次數，以及可點擊的 Strong's／詞典編號按鈕 |

> [!TIP]
> 以上兩個 SQLite 資料庫可透過**設定 → 檢查資料庫更新**自動下載，或手動放入 `~/accordbible/data/lookup/` 後點擊**重新掃描資料**。

---

## 使用方式

1. **查詢詞彙：**
   - 在**聖經區**或**工具區**選取英文、中文、希伯來文或希臘文詞彙（若兩區同時有選取文字，**聖經區**優先）。
   - 點擊**選取操作列（Selection Bar）**上的**查詢（`abc`）**（預設開啟，可於**設定 → 功能開關 → 選取操作列**切換），或按快捷鍵 **`Ctrl+E`**（Windows／Linux）／**`Cmd+E`**（macOS）。
   - **選取操作列**提供純圖示快捷按鈕（依序）：**分享** *（行動版原生分享）*、**複製**、**查詢（`abc`）**、**搜尋聖經**、**搜尋工具（對觀經文至原文詞典）**、**經文筆記（自動附加至所選經節的筆記並開啟編輯器）**、**在代理中引用（精準帶入所選經節出處）**與**關閉**。
2. **在彈窗內瀏覽與發音：**
   - 系統會自動依文字辨識英文、中文、希伯來文或希臘文。
   - 點擊任何**同義詞**、**相關詞**或 **Strong's／詞典編號**可直接跳轉查詢或開啟**原文詞典**工具，並可用**返回**按鈕回溯查詢紀錄。
   - 也可直接在彈窗上方的**搜尋欄**輸入其他詞彙查詢。
   - 點擊彈窗頂部的**聖經（`menu_book`）按鈕**，可立即以當前查詢詞搜索聖經經文（並保留已記憶的書卷篩選）。
   - 點擊旁的**搜尋工具（`construction`）按鈕**，可開啟搜尋工具選單（**對觀經文**至**原文詞典**），直接以當前查詢詞在指定工具中搜尋。
   - 點擊**喇叭按鈕**即可離線朗讀該詞彙。

---

## 口音設定

在**設定**中可指定偏好口音（同時套用於詞彙查詢與其他語音功能）：

| 設定項目 | 選項 | 預設值 |
|---|---|---|
| **英文口音（English Accent）** | `美式（American / en-US）`、`英式（British / en-GB）` | `美式（American）` |
| **中文口音（Chinese Accent）** | `普通話／國語（Mandarin / zh-CN）`、`粵語（Cantonese / zh-HK）` | `普通話／國語（Mandarin）` |

---

## 各平台離線發音（TTS）設定指南

### macOS

- **開箱即用**：直接使用 macOS 內建 `say` 語音引擎，無需額外安裝。
- 自動選擇對應系統語音：
  - **美式英文**：Samantha、Ava、Allison、Alex 等（`en_US`）
  - **英式英文**：Daniel、Serena、Kate、Oliver 等（`en_GB`）
  - **普通話／國語**：Tingting、Meijia、Li-mu 等（`zh_CN`／`zh_TW`）
  - **粵語**：Sinji（`zh_HK`）
  - **希伯來文**：Carmit（`he_IL`）*（自動移除吟誦符號以確保清晰發音）*
  - **希臘文**：Melina（`el_GR`）*（自動將多調重音轉為單調以確保清晰發音）*
- **下載更高音質或缺少的語音**：前往 **系統設定 → 輔助使用 → 朗讀內容 → 系統聲音 → 管理聲音…**，下載英文（美國／英國）、國語／普通話、粵語（香港）、希伯來文或希臘文的增強版語音。
- *(選用)* 若您在 `~/accordbible/data/tts/` 安裝了 Piper 或 Sherpa-ONNX 執行檔與模型，同心聖經 會自動優先使用。

---

### Windows

- **開箱即用**：透過 WebView2 使用 Windows 原生 OneCore 語音（`speechSynthesis`），無需額外安裝。
- **補齊缺少的口音**：前往 **Windows 設定 → 時間與語言 → 語音 → 管理語音 → 新增語音**，安裝：
  - **英文（美國）**／**英文（英國）**
  - **中文（簡體，中國）**（普通話）
  - **中文（繁體，香港特別行政區）**（粵語）
  - **希伯來文（以色列）**（`he-IL`）與**希臘文（希臘）**（`el-GR`）
- *(選用)* 若在 `~/accordbible/data/tts/` 放入 `piper.exe` 或 `sherpa-onnx-offline-tts.exe` 與 `.onnx` 模型，同心聖經 會優先使用神經網路語音。

---

### Linux（Ubuntu / Debian / Arch 等）

Linux 版本支援高品質離線神經網路語音：**Piper**（美式英文、英式英文、普通話）與 **Sherpa-ONNX**（粵語），若未安裝則自動回退至 `espeak-ng`／`espeak`／`spd-say`。

#### 1. 語音模型目錄（`~/accordbible/data/tts/`）— 點擊發音時自動按需下載

您**無需**手動下載語音模型。在 Linux 上，當您點擊**喇叭按鈕**時，若所選口音的模型尚未安裝（且系統已安裝對應的 `piper` 或 `sherpa-onnx-offline-tts` 執行檔），同心聖經 會**自動按需下載**至 `~/accordbible/data/tts/` 並顯示進度通知，下載完成後立即播放：

| 口音 | 引擎 | 自動下載至 `~/accordbible/data/tts/` 的檔案 |
|---|---|---|
| **美式英文** | Piper | `en_US-lessac-high.onnx` + `en_US-lessac-high.onnx.json` |
| **英式英文** | Piper | `en_GB-cori-high.onnx` + `en_GB-cori-high.onnx.json` |
| **普通話** | Piper | `zh_CN-huayan-medium.onnx` + `zh_CN-huayan-medium.onnx.json` |
| **粵語** | Sherpa-ONNX | `vits-cantonese-hf-xiaomaiiwn/`（內含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt`、`rule.fst`） |
| **希伯來文** | Piper | `he_IL-saspeech-medium.onnx` + `he_IL-saspeech-medium.onnx.json` |
| **希臘文** | Piper | `el_GR-rapunzelina-medium.onnx` + `el_GR-rapunzelina-medium.onnx.json` |

*(您亦可手動放入 `~/accordbible/data/tts/`、`~/.local/share/piper`、`~/.local/share/piper-voices`、`~/.local/share/sherpa-onnx` 或 `/usr/share/piper-voices`。)*

#### 2. 安裝 `piper`（英文與普通話）

> [!WARNING]
> 請**勿**在 Ubuntu／Debian 執行 `sudo apt install piper`——該套件是 `libratbag` 電競滑鼠設定工具（`/usr/bin/piper`），並非 Piper TTS！

**方式 A — 預編譯 Linux 執行檔（推薦，無需 Python）：**
```bash
mkdir -p ~/accordbible/data/tts ~/.local/bin
# x86_64（Intel/AMD）；若為 ARM64 請改用 piper_linux_aarch64.tar.gz
curl -L https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_linux_x86_64.tar.gz \
  | tar -xz -C ~/accordbible/data/tts/
ln -sf ~/accordbible/data/tts/piper/piper ~/.local/bin/piper
```
*（請保留 `~/accordbible/data/tts/piper/` 內的 `.so` 函式庫與 `espeak-ng-data/` 資料夾。）*

**方式 B — 使用 Python `pip`：**
```bash
pip install --user piper-tts
# 若安裝於虛擬環境內，建議軟連結至 ~/.local/bin 以便桌面圖示啟動時也能找到：
# pip install piper-tts
# mkdir -p ~/.local/bin && ln -sf "$(which piper)" ~/.local/bin/piper
```

驗證是否為正確的 Piper TTS 執行檔：
```bash
piper --help
# 應顯示：-m FILE --model FILE  path to onnx model file
```

#### 3. 安裝 `sherpa-onnx-offline-tts`（粵語）

**方式 A — 使用 Python `pip`（最簡便）：**
```bash
pip install --user sherpa-onnx sherpa-onnx-bin
```
若安裝在 Python 虛擬環境內（例如 `~/ai`），請將 `sherpa-onnx-offline-tts` 軟連結至 `~/.local/bin/`，確保從桌面選單啟動 同心聖經 時也能找到：
```bash
pip install sherpa-onnx sherpa-onnx-bin
mkdir -p ~/.local/bin
ln -sf "$(which sherpa-onnx-offline-tts)" ~/.local/bin/sherpa-onnx-offline-tts
```

**方式 B — 預編譯 Linux 執行檔：**
從 [k2-fsa/sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases) 下載最新 Linux 壓縮檔，解壓至（例如）`~/accordbible/data/tts/sherpa-onnx/`，並將 `bin/sherpa-onnx-offline-tts` 軟連結至 `~/.local/bin/sherpa-onnx-offline-tts`。

驗證是否已安裝：
```bash
which sherpa-onnx-offline-tts
```

#### 4. 輕量備用引擎（`espeak-ng`）

若未安裝 Piper 或 Sherpa-ONNX，系統會自動回退至 `espeak-ng`（或 `espeak`／`spd-say`）：
```bash
sudo apt install espeak-ng
```

---

### 行動裝置（Android 與 iOS — 同心聖經 Mobile）

- **開箱即用**：直接使用手機系統原生 TTS，無需額外下載 `.onnx` 模型或佔用儲存空間。
- **Android**：前往 **設定 → 系統 → 語言與輸入設定 → 文字轉語音輸出**（Google 語音辨識與合成），下載英文（美國／英國）、中文（普通話）與粵語（香港）離線語音資料。
- **iOS**：前往 **設定 → 輔助使用 → 朗讀內容 → 聲音**，下載對應口音的離線語音。

---

## 疑難排解（Troubleshooting）

### 1. Linux 已下載模型，但發音仍聽起來像機械音（`espeak`）

請依序檢查以下五項常見原因：

1. **`~/accordbible/data/tts/` 內存在 macOS 的 `__MACOSX/` 資料夾**
   - 解壓在 macOS 建立的 `.zip` 壓縮檔時，會產生 `__MACOSX/` 資料夾及極小的 `._*.onnx` 詮釋資料檔。
   - **解決方式**：刪除該資料夾，並確認使用最新版 同心聖經：
     ```bash
     rm -rf ~/accordbible/data/tts/__MACOSX
     ```
2. **Ubuntu 的 `/usr/bin/piper` 滑鼠工具覆蓋了 Piper TTS**
   - 執行 `piper --model ...` 會出現 `Unknown option --model`。
   - **解決方式**：將真正的 Piper TTS 安裝至 `~/.local/bin/piper` 或 `~/accordbible/data/tts/piper/piper`（同心聖經 會優先檢查這些路徑並驗證 `--help` 包含 `--model`）。
3. **執行檔名稱錯誤（`sherpa-onnx` 與 `sherpa-onnx-offline-tts`）**
   - 名為 `sherpa-onnx` 的執行檔是語音辨識（ASR）工具；粵語朗讀需要的是 **`sherpa-onnx-offline-tts`**。
   - **解決方式**：在同一個 `bin/` 資料夾找到 `sherpa-onnx-offline-tts`，並軟連結到 `~/.local/bin/sherpa-onnx-offline-tts`。
4. **從桌面選單啟動時未載入 `~/.bashrc` 的 `PATH`**
   - 在終端機啟動正常，但點擊桌面圖示啟動卻回退到 `espeak`。
   - **解決方式**：將 `piper` 與 `sherpa-onnx-offline-tts` 軟連結到 `~/.local/bin/`（同心聖經 會主動搜尋 `~/.local/bin/`）。
5. **缺少配套模型檔案**
   - 每個 Piper `.onnx` 檔旁都必須有對應的 `.onnx.json` 設定檔。
   - Sherpa-ONNX 粵語資料夾內必須同時包含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt` 與 `rule.fst`。

#### Linux 快速診斷指令

在終端機執行以下指令，即可獨立驗證執行檔與模型是否正常：

```bash
# 1. 檢查執行檔路徑與版本
which -a piper sherpa-onnx-offline-tts
piper --help 2>&1 | head -n 10

# 2. 檢查模型檔案（確認沒有 __MACOSX 資料夾）
ls -lh ~/accordbible/data/tts/
ls -lh ~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/

# 3. 直接測試 Piper（英文與普通話）
echo "grace" | piper --model ~/accordbible/data/tts/en_US-lessac-high.onnx --output_file /tmp/test_en.wav && ls -lh /tmp/test_en.wav
echo "恩典" | piper --model ~/accordbible/data/tts/zh_CN-huayan-medium.onnx --output_file /tmp/test_zh.wav && ls -lh /tmp/test_zh.wav

# 4. 直接測試 Sherpa-ONNX（粵語）
sherpa-onnx-offline-tts \
  --vits-model=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/vits-cantonese-hf-xiaomaiiwn.onnx \
  --vits-tokens=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/tokens.txt \
  --vits-lexicon=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/lexicon.txt \
  --tts-rule-fsts=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/rule.fst \
  --output-filename=/tmp/test_yue.wav \
  "恩典" && ls -lh /tmp/test_yue.wav
```

### 2. 查詢顯示找不到詞彙或沒有結果

- 確認 `~/accordbible/data/lookup/` 中存在 `english.sqlite` 與 `chinese.sqlite`。
- 開啟**設定 → 檢查資料庫更新**下載資料庫，或手動放入後點擊**重新掃描資料**。

### 3. macOS／Windows／手機口音不符或無聲音

- 在**設定**確認 **英文口音** 與 **中文口音** 選項並點擊**儲存**。
- 確認作業系統的語音／輔助使用設定已下載對應語音包（如英式 `en-GB` 或香港粵語 `zh-HK`）。
