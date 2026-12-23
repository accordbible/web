# 词汇查询与离线发音（Word Lookup & TTS）

同心圣经 内置完全离线的**英文、中文、希伯来文与希腊文词汇查询**弹窗，并集成**离线文字转语音（TTS）发音**功能。只需在**圣经区**或**工具区**选中任意英文、中文、希伯来文或希腊文词汇，即可查看释义、形态学解析、音标／拼音、例句、同义词，并以您偏好的口音朗读。

---

## 内置离线词典与数据来源

| 数据库文件 | 数据来源与许可 | 功能特色 |
|---|---|---|
| `~/accordbible/data/lookup/english.sqlite` | **[Open English WordNet (OEWN) Plus](https://en-word.net/)**（`CC BY 4.0`）＋ **[AccordBible Bible Names](https://github.com/accordbible/bible-names)**（简体中文经 [OpenCC](https://github.com/BYVoid/OpenCC) 转换） | WordNet 释义、例句、同义词、词形还原（`took`／`taken` → `take`），**并集成 3,079 条圣经专名**（英文、繁体／简体中文、`<heb>`／`<grk>` 原词、音译、词源含义、出现次数、可点击首次出现经文、词典／人物／地点链接与别名参照） |
| `~/accordbible/data/lookup/chinese.sqlite` | **[萌典（MOEDict）](https://github.com/g0v/moedict-data)**（重编国语辞典修订本）＋ **[CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)**（`CC BY-SA 4.0`） | 支持简体与繁体中文、汉语拼音与注音读音、中中与中英释义、例句及相关词汇跳转（同时显示 `english.sqlite` 中匹配的圣经专名） |
| `~/accordbible/data/morphology.sqlite` 与 `morphologyLXX.sqlite` | **核心圣经形态学数据库（MT、NT 与 LXX）** | 离线**希伯来文与希腊文**词汇查询，并以 `<heb>`／`<grk>` 标签渲染：自动归一化希腊文多调重音／气息号／词尾 σ 与希伯来文吟诵符号／元音，自动拆解 1–2 个希伯来文不可分前缀（如 `בְּאֵידְכֶם` → `בְּ` + `אֵידְכֶם`），合并 NT 与 LXX（含 LXX 中文释义），显示原形、音译、IPA 音标、释义、形态学解析、出现次数，以及可点击的 Strong's／词典编号按钮 |

> [!TIP]
> 以上两个 SQLite 数据库可通过**设置 → 检查数据库更新**自动下载，或手动放入 `~/accordbible/data/lookup/` 后点击**重新扫描数据**。

---

## 使用方式

1. **查询词汇：**
   - 在**圣经区**或**工具区**选中英文、中文、希伯来文或希腊文词汇（若两区同时有选中文字，**圣经区**优先）。
   - 点击**选中操作栏（Selection Bar）**上的**查询（`abc`）**（默认开启，可在**设置 → 功能开关 → 选中操作栏**切换），或按快捷键 **`Ctrl+E`**（Windows／Linux）／**`Cmd+E`**（macOS）。
   - **选中操作栏**提供纯图标快捷按钮（依序）：**分享** *（移动版原生分享）*、**复制**、**查询（`abc`）**、**搜索圣经**、**搜索工具（对观经文至原文词典）**、**经文笔记（自动附加到所选经节的笔记并打开编辑器）**、**在代理中引用（精准带入所选经节出处）**与**关闭**。
2. **在弹窗内浏览与发音：**
   - 系统会自动依文字识别英文、中文、希伯来文或希腊文。
   - 点击任意**同义词**、**相关词**或 **Strong's／词典编号**可直接跳转查询或打开**原文词典**工具，并可用**返回**按钮回溯查询历史。
   - 也可直接在弹窗顶部的**搜索栏**输入其他词汇查询。
   - 点击弹窗顶部的**圣经（`menu_book`）按钮**，可立即以当前查询词搜索圣经经文（并保留已记忆的书卷筛选）。
   - 点击旁的**搜索工具（`construction`）按钮**，可打开搜索工具菜单（**对观经文**至**原文词典**），直接以当前查询词在指定工具中搜索。
   - 点击**喇叭按钮**即可离线朗读该词汇。

---

## 口音设置

在**设置**中可指定偏好口音（同时适用于词汇查询及其他语音功能）：

| 设置项 | 选项 | 默认值 |
|---|---|---|
| **英文口音（English Accent）** | `美式（American / en-US）`、`英式（British / en-GB）` | `美式（American）` |
| **中文口音（Chinese Accent）** | `普通话（Mandarin / zh-CN）`、`粤语（Cantonese / zh-HK）` | `普通话（Mandarin）` |

---

## 各平台离线发音（TTS）设置指南

### macOS

- **开箱即用**：直接使用 macOS 内置 `say` 语音引擎，无需额外安装。
- 自动选择对应系统语音：
  - **美式英文**：Samantha、Ava、Allison、Alex 等（`en_US`）
  - **英式英文**：Daniel、Serena、Kate、Oliver 等（`en_GB`）
  - **普通话**：Tingting、Meijia、Li-mu 等（`zh_CN`／`zh_TW`）
  - **粤语**：Sinji（`zh_HK`）
  - **希伯来文**：Carmit（`he_IL`）*（自动移除吟诵符号以确保清晰发音）*
  - **希腊文**：Melina（`el_GR`）*（自动将多调重音转为单调以确保清晰发音）*
- **下载更高音质或缺少的语音**：前往 **系统设置 → 辅助功能 → 朗读内容 → 系统声音 → 管理声音…**，下载英文（美国／英国）、普通话、粤语（香港）、希伯来文或希腊文的增强版语音。
- *(可选)* 若您在 `~/accordbible/data/tts/` 安装了 Piper 或 Sherpa-ONNX 可执行文件与模型，同心圣经 会自动优先使用。

---

### Windows

- **开箱即用**：通过 WebView2 使用 Windows 原生 OneCore 语音（`speechSynthesis`），无需额外安装。
- **补齐缺少的口音**：前往 **Windows 设置 → 时间和语言 → 语音 → 管理语音 → 添加语音**，安装：
  - **英语（美国）**／**英语（英国）**
  - **中文（简体，中国）**（普通话）
  - **中文（繁体，香港特别行政区）**（粤语）
  - **希伯来文（以色列）**（`he-IL`）与**希腊文（希腊）**（`el-GR`）
- *(可选)* 若在 `~/accordbible/data/tts/` 放入 `piper.exe` 或 `sherpa-onnx-offline-tts.exe` 与 `.onnx` 模型，同心圣经 会优先使用神经网络语音。

---

### Linux（Ubuntu / Debian / Arch 等）

Linux 版本支持高质量离线神经网络语音：**Piper**（美式英文、英式英文、普通话）与 **Sherpa-ONNX**（粤语），若未安装则自动回退至 `espeak-ng`／`espeak`／`spd-say`。

#### 1. 语音模型目录（`~/accordbible/data/tts/`）— 点击发音时自动按需下载

您**无需**手动下载语音模型。在 Linux 上，当您点击**喇叭按钮**时，若所选口音的模型尚未安装（且系统已安装对应的 `piper` 或 `sherpa-onnx-offline-tts` 可执行文件），同心圣经 会**自动按需下载**到 `~/accordbible/data/tts/` 并显示进度通知，下载完成后立即播放：

| 口音 | 引擎 | 自动下载至 `~/accordbible/data/tts/` 的文件 |
|---|---|---|
| **美式英文** | Piper | `en_US-lessac-high.onnx` + `en_US-lessac-high.onnx.json` |
| **英式英文** | Piper | `en_GB-cori-high.onnx` + `en_GB-cori-high.onnx.json` |
| **普通话** | Piper | `zh_CN-huayan-medium.onnx` + `zh_CN-huayan-medium.onnx.json` |
| **粤语** | Sherpa-ONNX | `vits-cantonese-hf-xiaomaiiwn/`（内含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt`、`rule.fst`） |
| **希伯来文** | Piper | `he_IL-saspeech-medium.onnx` + `he_IL-saspeech-medium.onnx.json` |
| **希腊文** | Piper | `el_GR-rapunzelina-medium.onnx` + `el_GR-rapunzelina-medium.onnx.json` |

*(您也可手动放入 `~/accordbible/data/tts/`、`~/.local/share/piper`、`~/.local/share/piper-voices`、`~/.local/share/sherpa-onnx` 或 `/usr/share/piper-voices`。)*

#### 2. 安装 `piper`（英文与普通话）

> [!WARNING]
> 请**不要**在 Ubuntu／Debian 执行 `sudo apt install piper`——该软件包是 `libratbag` 游戏鼠标配置工具（`/usr/bin/piper`），并非 Piper TTS！

**方式 A — 预编译 Linux 可执行文件（推荐，无需 Python）：**
```bash
mkdir -p ~/accordbible/data/tts ~/.local/bin
# x86_64（Intel/AMD）；若为 ARM64 请改用 piper_linux_aarch64.tar.gz
curl -L https://github.com/rhasspy/piper/releases/download/2023.11.14-2/piper_linux_x86_64.tar.gz \
  | tar -xz -C ~/accordbible/data/tts/
ln -sf ~/accordbible/data/tts/piper/piper ~/.local/bin/piper
```
*（请保留 `~/accordbible/data/tts/piper/` 内的 `.so` 动态库与 `espeak-ng-data/` 文件夹。）*

**方式 B — 使用 Python `pip`：**
```bash
pip install --user piper-tts
# 若安装在虚拟环境内，建议软链接至 ~/.local/bin 以便桌面图标启动时也能找到：
# pip install piper-tts
# mkdir -p ~/.local/bin && ln -sf "$(which piper)" ~/.local/bin/piper
```

验证是否为正确的 Piper TTS 可执行文件：
```bash
piper --help
# 应显示：-m FILE --model FILE  path to onnx model file
```

#### 3. 安装 `sherpa-onnx-offline-tts`（粤语）

**方式 A — 使用 Python `pip`（最简便）：**
```bash
pip install --user sherpa-onnx sherpa-onnx-bin
```
若安装在 Python 虚拟环境内（例如 `~/ai`），请将 `sherpa-onnx-offline-tts` 软链接至 `~/.local/bin/`，确保从桌面菜单启动 同心圣经 时也能找到：
```bash
pip install sherpa-onnx sherpa-onnx-bin
mkdir -p ~/.local/bin
ln -sf "$(which sherpa-onnx-offline-tts)" ~/.local/bin/sherpa-onnx-offline-tts
```

**方式 B — 预编译 Linux 可执行文件：**
从 [k2-fsa/sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/releases) 下载最新 Linux 压缩包，解压至（例如）`~/accordbible/data/tts/sherpa-onnx/`，并将 `bin/sherpa-onnx-offline-tts` 软链接至 `~/.local/bin/sherpa-onnx-offline-tts`。

验证是否已安装：
```bash
which sherpa-onnx-offline-tts
```

#### 4. 轻量备用引擎（`espeak-ng`）

若未安装 Piper 或 Sherpa-ONNX，系统会自动回退至 `espeak-ng`（或 `espeak`／`spd-say`）：
```bash
sudo apt install espeak-ng
```

---

### 移动设备（Android 与 iOS — 同心圣经 Mobile）

- **开箱即用**：直接使用手机系统原生 TTS，无需额外下载 `.onnx` 模型或占用存储空间。
- **Android**：前往 **设置 → 系统 → 语言和输入法 → 文字转语音输出**（Google 语音识别与合成），下载英文（美国／英国）、中文（普通话）与粤语（香港）离线语音数据。
- **iOS**：前往 **设置 → 辅助功能 → 朗读内容 → 声音**，下载对应口音的离线语音。

---

## 故障排查（Troubleshooting）

### 1. Linux 已下载模型，但发音仍听起来像机械音（`espeak`）

请按顺序检查以下五项常见原因：

1. **`~/accordbible/data/tts/` 内存在 macOS 的 `__MACOSX/` 文件夹**
   - 解压在 macOS 创建的 `.zip` 压缩包时，会产生 `__MACOSX/` 文件夹及极小的 `._*.onnx` 元数据文件。
   - **解决方法**：删除该文件夹，并确认使用最新版 同心圣经：
     ```bash
     rm -rf ~/accordbible/data/tts/__MACOSX
     ```
2. **Ubuntu 的 `/usr/bin/piper` 鼠标工具覆盖了 Piper TTS**
   - 执行 `piper --model ...` 会报错 `Unknown option --model`。
   - **解决方法**：将真正的 Piper TTS 安装到 `~/.local/bin/piper` 或 `~/accordbible/data/tts/piper/piper`（同心圣经 会优先检查这些路径并验证 `--help` 包含 `--model`）。
3. **可执行文件名错误（`sherpa-onnx` 与 `sherpa-onnx-offline-tts`）**
   - 名为 `sherpa-onnx` 的可执行文件是语音识别（ASR）工具；粤语朗读需要的是 **`sherpa-onnx-offline-tts`**。
   - **解决方法**：在同一 `bin/` 目录中找到 `sherpa-onnx-offline-tts`，并软链接到 `~/.local/bin/sherpa-onnx-offline-tts`。
4. **从桌面菜单启动时未加载 `~/.bashrc` 的 `PATH`**
   - 在终端启动正常，但点击桌面图标启动却回退到 `espeak`。
   - **解决方法**：将 `piper` 与 `sherpa-onnx-offline-tts` 软链接到 `~/.local/bin/`（同心圣经 会主动扫描 `~/.local/bin/`）。
5. **缺少配套模型文件**
   - 每个 Piper `.onnx` 文件旁都必须有对应的 `.onnx.json` 配置文件。
   - Sherpa-ONNX 粤语文件夹内必须同时包含 `vits-cantonese-hf-xiaomaiiwn.onnx`、`tokens.txt`、`lexicon.txt` 与 `rule.fst`。

#### Linux 快速诊断命令

在终端执行以下命令，即可独立验证可执行文件与模型是否正常：

```bash
# 1. 检查可执行文件路径与版本
which -a piper sherpa-onnx-offline-tts
piper --help 2>&1 | head -n 10

# 2. 检查模型文件（确认没有 __MACOSX 文件夹）
ls -lh ~/accordbible/data/tts/
ls -lh ~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/

# 3. 直接测试 Piper（英文与普通话）
echo "grace" | piper --model ~/accordbible/data/tts/en_US-lessac-high.onnx --output_file /tmp/test_en.wav && ls -lh /tmp/test_en.wav
echo "恩典" | piper --model ~/accordbible/data/tts/zh_CN-huayan-medium.onnx --output_file /tmp/test_zh.wav && ls -lh /tmp/test_zh.wav

# 4. 直接测试 Sherpa-ONNX（粤语）
sherpa-onnx-offline-tts \
  --vits-model=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/vits-cantonese-hf-xiaomaiiwn.onnx \
  --vits-tokens=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/tokens.txt \
  --vits-lexicon=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/lexicon.txt \
  --tts-rule-fsts=~/accordbible/data/tts/vits-cantonese-hf-xiaomaiiwn/rule.fst \
  --output-filename=/tmp/test_yue.wav \
  "恩典" && ls -lh /tmp/test_yue.wav
```

### 2. 查询提示找不到词汇或没有结果

- 确认 `~/accordbible/data/lookup/` 中存在 `english.sqlite` 与 `chinese.sqlite`。
- 打开**设置 → 检查数据库更新**下载数据库，或手动放入后点击**重新扫描数据**。

### 3. macOS／Windows／手机口音不符或无声音

- 在**设置**确认 **英文口音** 与 **中文口音** 选项并点击**保存**。
- 确认操作系统的语音／辅助功能设置已下载对应语音包（如英式 `en-GB` 或香港粤语 `zh-HK`）。
