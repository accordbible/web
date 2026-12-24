# 同心聖經 代理（網頁版）

**同心聖經 代理（AccordBible Agents）** 將已登入的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即時 `/` 經文查詢與工作區檔案瀏覽器（`studies/`、`preferences/`、`images/`、`notes/`、`export/`、`bibles/`）直接整合進 **同心聖經 網頁版**。

---

## 網頁版使用代理的兩種方式

### 方式一：使用網頁伺服器內建代理（Built-in Server Agents）
直接使用架設在同心聖經網頁伺服器上的 AI CLI，無需在自己電腦架設額外伺服器：

- **使用 Custom Access Token（自訂存取權杖）**：在 **設定 → Custom Access Token** 填入權杖，於隔離的 `~/accordbible/agentic-workspace-custom/` 工作區使用管理者開放的代理。
- **使用 Developer Access Token（開發者存取權杖）**：在 **設定 → Developer Access Token** 填入開發者權杖，於 `~/accordbible/agentic-workspace/` 使用完整內建代理。*（兩者皆輸入時以開發者權杖與工作區優先。）*
- **本機自架開放模式**：於 `localhost` 或信任區域網路執行 `accordbible-web` 且兩個權杖皆留空時，自動啟用內建代理。

> **注意：** 若要使用網頁伺服器內建代理，請確認 **Bring Your Own Agents → Remote Agent Server URL** 為**空白**；清空網址並點擊**儲存**即可立刻切回內建代理。

### 方式二：自備代理（Bring Your Own Agents / 遠端代理伺服器）
沒有公開網頁站的權杖，或想使用自己的 AI CLI 與個人研究檔案？請在 **設定 → Bring Your Own Agents** 直接從瀏覽器連線至遠端代理伺服器：

1. **已有配對連結（Pairing URI）？** 向伺服器管理者／開發者取得 `agentapp://connect?...`。
2. **自行架設伺服器 *（推薦）*：** 依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 架設 `accordbible-agent-server`（預設連接埠 `33378`），或參閱 [遠端代理伺服器設定指南](remote_agent_server.md)。若已執行 `remote-agent-server-client-app`（連接埠 `9420`），直接加入 `~/accordbible/agentic-workspace` 即可。
3. 貼上 **Pairing URI** 點擊 **Import URI**（或手動填入 URL + Token 後點擊 **Test & Load**），然後點擊**儲存**。

---

## 完整代理介面操作指南

### 頂部工具列

| 按鈕 | 圖示 | 功能 |
|---|---|---|
| **後端選擇器** | 下拉選單 | 切換 `agy`、`claude`、`grok`、`codex`。 |
| **角色與技能** | `tune` | 展開／收合可搜尋的 **Persona** 與 **Skill** 下拉選單。 |
| **已儲存研究** | `folder` | 開啟工作區檔案瀏覽器。 |
| **歷史對話** | `history` | 檢視、繼續或刪除先前對話。 |
| **新對話** | `add_comment` | 清除目前 CLI 工作階段並開始新對話。 |
| **清除** | `delete_sweep` | 清除目前畫面上的對話紀錄。 |
| **匯出 DOCX** | `download` | 匯出目前對話為 `.docx`。 |
| **分享** | `share` | 分享對話內容或複製至剪貼簿。 |

---

### 輸入框上方工具列

1. **引用反白文字（Quote highlight，`format_quote`）** — 擷取您在聖經窗格、研經工具或代理回覆中**實際反白選取的文字**及其所在的**精確經文出處**（而非頂端捲動節數），以可移除標籤顯示文字預覽 + 出處，滑鼠懸停可看完整內容。
2. **引用本節經文（Quote this verse，`menu_book`）** — 附上目前作用中經文的完整文字（如 `NET John 3:16`）。
3. **預設指令（Presets，`bolt`）** — 位於「引用本節經文」與「建議」之間，依序提供 10 個針對目前經文的指令：

   | 選單項目 | 送出指令 | 執行方式 |
   |---|---|---|
   | **Bible** | `/bible <目前譯本> <出處>` | 即時查詢 *（自動採用目前聖經窗格譯本，覆寫 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <書卷>` | 即時基準書卷導論查詢 |
   | **Chapter Summary** | `/summary <書卷> <章>` | 即時基準章節摘要查詢 |
   | **Commentary** | `/commentary <常用註釋> <出處>` | 即時查詢 |
   | **Cross-references** | `/xrefs <目前譯本> <出處>` | 即時查詢 |
   | **Morphology** | `/morphology <出處>` | 即時查詢 |
   | **Interlinear** | `/interlinear <出處>` | 即時查詢 |
   | **Hebrew/Greek** | `/original <出處>` | 即時查詢 |
   | **Testimony** | `/testimony <出處>` | **完整 AI CLI 技能**（本地資料庫 + 網路查證 + 經文查詢 + 儲存至 `studies/`） |
   | **Application** | `/application <出處>` | **完整 AI CLI 技能** |

4. **建議（Suggestion，`auto_awesome`）** — 5 種內建提問範本（**Full Analysis**、**Structural Outline**、**Word Study**、**Cross-references**、**Practical Living**），點選後自動附上目前經文並填入輸入框。
5. **自動捲動（Auto-scroll）** — 串流回覆時自動捲動至底部。

---

## `/` 指令、指定聖經譯本與技能更新

- **在 `/bible` 指定不同譯本**：將譯本縮寫放在 `/bible` 後面、出處前面，例如：
  - `/bible KJV John 3:16`（單一譯本）
  - `/bible KJV NET CUV John 3:16` 或 `/bible BSB, ESV Romans 8:1-4`（多譯本對照）
  - `/bible John 3:16`（使用 `preferences/bible.md` 預設譯本）
  - 點擊 **Presets (`bolt`) → Bible** 自動採用目前聖經窗格譯本。
- **直接查詢**：`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`。
- **完整 AI CLI 技能**：`/testimony`、`/application`、`/update-agents` 與所有自由提問皆交由 AI CLI 完整執行。
- **更新技能（`/update-agents`）**：從 `agentic-workspace` 執行時會同時更新並存的 `agentic-workspace-custom`（若存在），並完整保留兩邊的使用者檔案與 `preferences/`。

---

## 開發者參考與相關說明

- **元件**：`frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue`
- **選取追蹤**：`selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）
- **查詢路由**：`internal/ai/retriever.go`（排除 `/testimony`、`/application`）
- **遠端瀏覽器直連用戶端**：`frontend/src/bridge/remoteAgentClient.ts`、`frontend/src/bridge/wails.ts`
- **工作區隔離**：`web_server.go`（`workspaceForAccess`）與 `workspace_files.go`（`workspaceSharesNotesDir()`）
- **[自備代理 / 遠端代理伺服器設定指南](remote_agent_server.md)** | **[`accordbible/agents`](https://github.com/accordbible/agents)** | **[技術架構說明（英文）](../../english/agents/accordbible_agents.md)**
