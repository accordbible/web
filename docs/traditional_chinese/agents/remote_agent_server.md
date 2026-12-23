# 遠端代理伺服器設定指南（Bring Your Own Agents）

AccordBible Web 支援從瀏覽器直接連線至您自己的代理伺服器（**Bring Your Own Agents**），無需網站主機的 Developer Access Token 即可使用。

支援的伺服器（皆採用統一的 REST + WebSocket 協定）：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（建議 — 預設連接埠 `33378`）*：
   - 獨立 Go 伺服器（`accordbible-agent-server`），內建 AccordBible 工作區與聖經資料庫自動設定（`~/accordbible/agentic-workspace/` 與 `~/accordbible/data/`），並內嵌 Web/PWA 介面。
   - 使用獨立的 `ACCORDBIBLE_AGENT_SERVER_*` 環境變數，不會與同機的 `remote-agent-server-client-app` 衝突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（預設連接埠 `9420`）*：
   - 若您已架設 `agent-server`，只需將 `~/accordbible/agentic-workspace` 加入現有伺服器的工作區列表即可，無需額外架設第二台伺服器。

---

## 第一步：啟動 AccordBible Agent Server

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 與自訂連接埠：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

---

## 第二步：從 AccordBible Web 連線

1. 開啟 **AccordBible Web → 設定（齒輪圖示）→ Bring Your Own Agents**。
2. **快速配對：** 將終端機印出的 **`Pairing URI:`** 貼入 **Paste Pairing URI**，點擊 **Import URI**。
3. **手動設定：** 填入 **Remote Agent Server URL**（例如 `http://127.0.0.1:33378`、`http://192.168.1.50:33378`、`http://100.x.y.z:33378` 或 `https://agent.yourdomain.com`）與 **Remote Agent Token**，點擊 **Test & Load** 並選擇 **Remote Workspace**（預設 `accordbible`）。
4. 點擊 **儲存**。

所有代理請求、`/events` WebSocket 即時串流與工作區檔案操作（`studies/`、`images/` 等）皆會直接由您的瀏覽器與您自己的伺服器通訊，而回覆中的經文連結仍透過 `ResolveScriptureLink` 直接開啟聖經視窗。
