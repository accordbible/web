# 同心圣经 代理（网页版）

**同心圣经 代理（AccordBible Agents）** 将已登录的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即时 `/` 经文查询与工作区文件浏览器（`studies/`、`preferences/`、`images/`、`notes/`、`export/`、`bibles/`）直接整合进 **同心圣经 网页版**。

---

## 网页版使用代理的两种方式

### 方式一：使用网页服务器内置代理（Built-in Server Agents）
直接使用部署在同心圣经网页服务器上的 AI CLI，无需在自己电脑架设额外服务器：

- **使用 Custom Access Token（自定义访问令牌）**：在 **设置 → Custom Access Token** 填入令牌，于隔离的 `~/accordbible/agentic-workspace-custom/` 工作区使用管理员开放的代理。
- **使用 Developer Access Token（开发者访问令牌）**：在 **设置 → Developer Access Token** 填入开发者令牌，于 `~/accordbible/agentic-workspace/` 使用完整内置代理。*（两者均输入时以开发者令牌与工作区优先。）*
- **本地自建开放模式**：于 `localhost` 或信任局域网运行 `accordbible-web` 且两个令牌均留空时，自动启用内置代理。

> **注意：** 若要使用网页服务器内置代理，请确认 **Bring Your Own Agents → Remote Agent Server URL** 为**空白**；清空网址并点击**保存**即可立刻切回内置代理。

### 方式二：自带代理（Bring Your Own Agents / 远程代理服务器）
没有公开网页站的令牌，或想使用自己的 AI CLI 与个人研究文件？请在 **设置 → Bring Your Own Agents** 直接从浏览器连接至远程代理服务器：

1. **已有配对链接（Pairing URI）？** 向服务器管理员／开发者获取 `agentapp://connect?...`。
2. **自行架设服务器 *（推荐）*：** 依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 架设 `accordbible-agent-server`（默认端口 `33378`），或参阅 [远程代理服务器配置指南](remote_agent_server.md)。若已运行 `remote-agent-server-client-app`（端口 `9420`），直接加入 `~/accordbible/agentic-workspace` 即可。
3. 粘贴 **Pairing URI** 点击 **Import URI**（或手动填入 URL + Token 后点击 **Test & Load**），然后点击**保存**。

---

## 完整代理界面操作指南

### 顶部工具栏

| 按钮 | 图标 | 功能 |
|---|---|---|
| **后端选择器** | 下拉菜单 | 切换 `agy`、`claude`、`grok`、`codex`。 |
| **角色与技能** | `tune` | 展开／收起可搜索的 **Persona** 与 **Skill** 下拉菜单。 |
| **已保存研究** | `folder` | 打开工作区文件浏览器。 |
| **历史对话** | `history` | 查看、继续或删除先前对话。 |
| **新对话** | `add_comment` | 清除当前 CLI 会话并开始新对话。 |
| **清除** | `delete_sweep` | 清除当前画面上的对话记录。 |
| **导出 DOCX** | `download` | 导出当前对话为 `.docx`。 |
| **分享** | `share` | 分享对话内容或复制至剪贴板。 |

---

### 输入框上方工具栏

1. **引用选中文本（Quote highlight，`format_quote`）** — 截取您在圣经窗格、研经工具或代理回复中**实际选中高亮的文字**及其所在的**精确经文出处**（而非顶部滚动节数），以可移除标签显示文字预览 + 出处，悬停可看完整内容。
2. **引用本节经文（Quote this verse，`menu_book`）** — 附上当前活动经文的完整文本（如 `NET John 3:16`）。
3. **预设指令（Presets，`bolt`）** — 位于「引用本节经文」与「建议」之间，按以下顺序提供 10 个针对当前经文的指令：

   | 菜单项 | 发送指令 | 执行方式 |
   |---|---|---|
   | **Bible** | `/bible <当前译本> <出处>` | 即时查询 *（自动采用当前圣经窗格译本，覆盖 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <书卷>` | 即时基准书卷导论查询 |
   | **Chapter Summary** | `/summary <书卷> <章>` | 即时基准章节摘要查询 |
   | **Commentary** | `/commentary <常用注释> <出处>` | 即时查询 |
   | **Cross-references** | `/xrefs <当前译本> <出处>` | 即时查询 |
   | **Morphology** | `/morphology <出处>` | 即时查询 |
   | **Interlinear** | `/interlinear <出处>` | 即时查询 |
   | **Hebrew/Greek** | `/original <出处>` | 即时查询 |
   | **Testimony** | `/testimony <出处>` | **完整 AI CLI 技能**（本地数据库 + 网络查证 + 经文查询 + 保存至 `studies/`） |
   | **Application** | `/application <出处>` | **完整 AI CLI 技能** |

4. **建议（Suggestion，`auto_awesome`）** — 5 种内置提问模板（**Full Analysis**、**Structural Outline**、**Word Study**、**Cross-references**、**Practical Living**），点选后自动附上当前经文并填入输入框。
5. **自动滚动（Auto-scroll）** — 流式回复时自动滚动至底部。

---

## `/` 指令、指定圣经译本与技能更新

- **在 `/bible` 指定不同译本**：将译本缩写放在 `/bible` 后面、出处前面，例如：
  - `/bible KJV John 3:16`（单一译本）
  - `/bible KJV NET CUV John 3:16` 或 `/bible BSB, ESV Romans 8:1-4`（多译本对照）
  - `/bible John 3:16`（使用 `preferences/bible.md` 默认译本）
  - 点击 **Presets (`bolt`) → Bible** 自动采用当前圣经窗格译本。
- **直接查询**：`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`。
- **完整 AI CLI 技能**：`/testimony`、`/application`、`/update-agents` 与所有自由提问均交由 AI CLI 完整执行。
- **更新技能（`/update-agents`）**：从 `agentic-workspace` 运行时会同时更新并存的 `agentic-workspace-custom`（若存在），并完整保留两边的用户文件与 `preferences/`。

---

## 开发者参考与相关说明

- **组件**：`frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue`
- **选区追踪**：`selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）
- **查询路由**：`internal/ai/retriever.go`（排除 `/testimony`、`/application`）
- **远程浏览器直连客户端**：`frontend/src/bridge/remoteAgentClient.ts`、`frontend/src/bridge/wails.ts`
- **工作区隔离**：`web_server.go`（`workspaceForAccess`）与 `workspace_files.go`（`workspaceSharesNotesDir()`）
- **[自带代理 / 远程代理服务器配置指南](remote_agent_server.md)** | **[`accordbible/agents`](https://github.com/accordbible/agents)** | **[技术架构说明（英文）](../../english/agents/accordbible_agents.md)**
