# 远程代理服务器设置指南（Bring Your Own Agents）

AccordBible Web 支持从浏览器直接连接至您自己的代理服务器（**Bring Your Own Agents**），无需网站主机的 Developer Access Token 即可使用。

支持的服务器（均采用统一的 REST + WebSocket 协议）：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（推荐 — 默认端口 `33378`）*：
   - 独立 Go 服务器（`accordbible-agent-server`），内置 AccordBible 工作区与圣经数据库自动配置（`~/accordbible/agentic-workspace/` 与 `~/accordbible/data/`），并内嵌 Web/PWA 界面。
   - 使用独立的 `ACCORDBIBLE_AGENT_SERVER_*` 环境变量，不会与同机的 `remote-agent-server-client-app` 冲突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（默认端口 `9420`）*：
   - 若您已架设 `agent-server`，只需将 `~/accordbible/agentic-workspace` 加入现有服务器的工作区列表即可，无需额外架设第二台服务器。

---

## 第一步：启动 AccordBible Agent Server

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 与自定义端口：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

---

## 第二步：从 AccordBible Web 连接

1. 打开 **AccordBible Web → 设置（齿轮图标）→ Bring Your Own Agents**。
2. **快速配对：** 将终端输出的 **`Pairing URI:`** 粘贴至 **Paste Pairing URI**，点击 **Import URI**。
3. **手动配置：** 填写 **Remote Agent Server URL**（例如 `http://127.0.0.1:33378`、`http://192.168.1.50:33378`、`http://100.x.y.z:33378` 或 `https://agent.yourdomain.com`）与 **Remote Agent Token**，点击 **Test & Load** 并选择 **Remote Workspace**（默认 `accordbible`）。
4. 点击 **保存**。

所有代理请求、`/events` WebSocket 实时流与工作区文件操作（`studies/`、`images/` 等）都会直接由您的浏览器与您自己的服务器通信，而回复中的经文链接仍通过 `ResolveScriptureLink` 直接打开圣经窗口。
