# 同心聖經 代理（網頁版）

**同心聖經 代理（AccordBible Agents）** 將已登入的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即時 `/` 經文查詢與工作區檔案瀏覽器（`studies/`、`preferences/`、`images/`、`notes/`、`export/`、`bibles/`）直接整合進 **同心聖經 網頁版**。

---

## 網頁版使用代理的兩種方式

同心聖經網頁版支援**兩種獨立的代理模式**，您可以依需求任選其一：

### 方式一：使用網頁伺服器內建代理（Built-in Server Agents）
直接使用架設在同心聖經網頁伺服器上的 AI CLI，無需在自己的電腦架設額外伺服器：

- **使用 Custom Access Token（自訂存取權杖）**：向網頁伺服器管理者取得 **Custom Access Token** 並填入 **設定 → Custom Access Token**，即可在獨立隔離的工作區（`~/accordbible/agentic-workspace-custom/`）內使用管理者開放的代理。
- **使用 Developer Access Token（開發者存取權杖）**：在 **設定 → Developer Access Token** 填入開發者權杖，即可在開發者工作區（`~/accordbible/agentic-workspace/`）使用完整內建代理。*（若同時輸入兩個權杖，以開發者權杖與工作區優先。）*
- **本機自架開放模式（Local Open Mode）**：若您在自己的 `localhost` 或內部網路執行 `accordbible-web` 且兩個權杖皆留空，內建代理會自動啟用，無需輸入權杖。

> **注意：** 若要使用網頁伺服器內建代理，請確認 **Bring Your Own Agents → Remote Agent Server URL** 為**空白**；清空網址並點擊**儲存**即可立刻切回內建代理。

---

### 方式二：自備代理（Bring Your Own Agents / 遠端代理伺服器）
即使您在公開的同心聖經網頁站台上沒有 Custom 或 Developer Access Token——或者希望使用自己電腦／伺服器上的 AI CLI 並保留個人研究檔案——皆可透過 **設定 → Bring Your Own Agents** 讓瀏覽器**直接**連線至遠端代理伺服器（無需網頁站的開發者或自訂權杖）：

1. **取得或架設遠端代理伺服器**：
   - **已有配對連結（Pairing URI）？** 向伺服器管理者／開發者取得 `agentapp://connect?...` 配對連結（或伺服器網址 + Token）。
   - **自行架設伺服器 *（推薦）*：** 請依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的安裝與啟動說明架設 `accordbible-agent-server`（預設連接埠 `33378`，首次啟動自動建立工作區並下載聖經資料庫），或參閱 [遠端代理伺服器設定指南](remote_agent_server.md)。
   - **已在使用 `remote-agent-server-client-app`（連接埠 `9420`）？** 直接將 `~/accordbible/agentic-workspace` 加入現有伺服器的工作區清單即可，無需另開第二台伺服器。
2. **於同心聖經網頁版連線**：
   - 開啟 **設定（齒輪圖示）→ Bring Your Own Agents**。
   - **最快方式：** 將 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）貼上至 **Paste Pairing URI** 並點擊 **Import URI**。
   - **手動輸入：** 填入 **Remote Agent Server URL** 與 **Remote Agent Token**，點擊 **Test & Load** 並選擇 **Remote Workspace**（預設自動選擇 `accordbible`）。
   - 點擊**儲存**即可使用。

---

## 使用代理分頁

- **後端、角色與技能**：從左上角選單切換 AI CLI，點擊 **調整（`tune`）** 選擇角色（Persona）與技能（Skill）。
- **快速查詢（`⋮ 更多` 選單與 `/` 指令）**：點擊頂部工具列最右側的 **⋮（更多）** 按鈕，或在輸入框輸入 `/`，即可快速執行 `/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`、`/testimony` 以及 `/update-agents` 等技能。
- **引用與建議**：輸入框上方的圖示按鈕可快速 **引用反白文字**（`format_quote`）、**引用本節經文**（`menu_book`）、開啟 **建議提示**（`auto_awesome`）並切換 **自動捲動（Auto-scroll）**。
- **已儲存研究（`folder`）**：瀏覽、篩選、新增、編輯、重新命名、刪除與匯出工作區檔案（`studies/`、`preferences/`、`images/`、`export/`、`bibles/`、`notes/`），依最新修改時間排序。
- **智慧連結**：點擊經文連結直接跳轉至聖經窗格；點擊代理產生的 `.md` 研經文件或圖片則在內建閱讀器中直接開啟。

---

## 相關說明

- **[自備代理 / 遠端代理伺服器設定指南](remote_agent_server.md)**
- **[AccordBible Agents 伺服器專案（`accordbible/agents`）](https://github.com/accordbible/agents)**
- **[技術架構與權杖存取控管說明（英文）](../../english/agents/accordbible_agents.md)**
