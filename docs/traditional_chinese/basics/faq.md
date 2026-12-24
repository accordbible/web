# 常見問題 FAQ 與疑難排解

## 安裝與啟動

### macOS 提示「無法打開 AccordBible.app，因為無法驗證開發者」
若您下載的是未經公證或臨時簽署的建置版本，macOS Gatekeeper 可能會在首次啟動時阻擋。請在 Finder 中對 `AccordBible.app` 按右鍵（或按住 Control 點擊），選擇**打開**，並在確認對話框中點擊**打開**（或在終端機執行 `xattr -cr /Applications/AccordBible.app`）。

### 同心聖經 可以離線使用嗎？
可以。只要初次下載資料庫至 `~/accordbible/data/` 完成後，所有聖經閱讀、原文提示、30 多部註釋書、經文串珠、形態學、詞典、字典、地圖、筆記與純 Go 匯出皆可 100% 離線運作。若啟動時無法連線至 GitHub，程式會直接使用本地檔案啟動。

### 我已經有 同心聖經 Web 或 UniqueBible 的 `~/accordbible/data/`，會重新下載嗎？
不會。首次啟動時，同心聖經 會掃描您既有的 `~/accordbible/data/` 檔案並記錄至 `~/accordbible/.installed_manifest.json`，不會重複下載。

---

## 搜索與 AI

### 為什麼語義搜索顯示 Ollama 不可用？
語義搜索需要本機運行 [Ollama](https://ollama.com/download) 並安裝 `paraphrase-multilingual` 嵌入模型：
```bash
ollama pull paraphrase-multilingual
```
進行語義搜索前，請確認 Ollama 服務已在背景運行。

### 為什麼 同心聖經 代理中的某個 AI CLI（`agy`、`claude`、`grok`、`codex`）顯示為停用？
同心聖經 只會啟用系統上已安裝且可執行的 CLI（搜尋 `PATH`、`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin` 與 `~/.nvm`）。請在終端機安裝並登入該 CLI，然後重新啟動 同心聖經（或重新開啟代理標籤頁）。詳見 [遠端代理伺服器設定指南](../agents/remote_agent_server.md)。

---

## 筆記與同步

### 我的筆記儲存在哪裡？
所有單節、整章、書卷筆記與全局筆記本皆以純 Markdown 檔案儲存在 `~/accordbible/agentic-workspace/notes/`。

### 若 Google Drive 同步發生衝突會怎麼辦？
同心聖經 絕不會靜默覆蓋衝突的編輯。若本地與雲端在同步前均有修改，系統會在 `~/accordbible/agentic-workspace/notes/conflicts/` 建立衝突備份檔，讓您安全地檢視並合併內容。關於如何建立 Google 用戶端 ID 與用戶端密鑰的逐步指南，詳見[筆記、筆記本與 Google Drive 同步](../tools/tool_notes_notepad.md#google-drive-雙向同步)。

---

## 自訂資源

### 如何加入自己的 `.bible`、`.commentary` 或 `.book` 檔案？
將檔案放入 `~/accordbible/data_custom/` 對應的子資料夾（例如 `~/accordbible/data_custom/bibles/` 或 `~/accordbible/data_custom/commentaries/`），然後點擊**設定 → 重新掃描資源**（或重啟應用程式）。詳見[自訂資源](../integrations/custom_resources.md)。
