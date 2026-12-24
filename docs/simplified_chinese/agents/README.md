# 同心圣经 代理（网页版）

**同心圣经 代理（AccordBible Agents）** 将已登录的 AI CLI 代理（**Antigravity `agy`**、**Claude Code `claude`**、**Grok Build `grok`**、**Codex `codex`**）、角色、技能、即时 `/` 经文查询与工作区文件浏览器（`studies/`、`preferences/`、`images/`、`notes/`、`export/`、`bibles/`）直接整合进 **同心圣经 网页版**。

---

## 网页版使用代理的两种方式

同心圣经网页版支持**两种独立的代理模式**，您可以按需任选其一：

### 方式一：使用网页服务器内置代理（Built-in Server Agents）
直接使用部署在同心圣经网页服务器上的 AI CLI，无需在自己电脑上架设额外服务器：

- **使用 Custom Access Token（自定义访问令牌）**：向网页服务器管理员获取 **Custom Access Token** 并填入 **设置 → Custom Access Token**，即可在独立隔离的工作区（`~/accordbible/agentic-workspace-custom/`）内使用管理员开放的代理。
- **使用 Developer Access Token（开发者访问令牌）**：在 **设置 → Developer Access Token** 填入开发者令牌，即可在开发者工作区（`~/accordbible/agentic-workspace/`）使用完整内置代理。*（若同时输入两个令牌，以开发者令牌与工作区优先。）*
- **本地自建开放模式（Local Open Mode）**：若您在自己的 `localhost` 或局域网运行 `accordbible-web` 且两个令牌均留空，内置代理会自动启用，无需输入令牌。

> **注意：** 若要使用网页服务器内置代理，请确认 **Bring Your Own Agents → Remote Agent Server URL** 为**空白**；清空网址并点击**保存**即可立刻切回内置代理。

---

### 方式二：自带代理（Bring Your Own Agents / 远程代理服务器）
即使您在公开的同心圣经网页站点上没有 Custom 或 Developer Access Token——或者希望使用自己电脑／服务器上的 AI CLI 并保留个人研究文件——均可通过 **设置 → Bring Your Own Agents** 让浏览器**直接**连接至远程代理服务器（无需网页站的开发者或自定义令牌）：

1. **获取或架设远程代理服务器**：
   - **已有配对链接（Pairing URI）？** 向服务器管理员／开发者获取 `agentapp://connect?...` 配对链接（或服务器地址 + Token）。
   - **自行架设服务器 *（推荐）*：** 请依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的安装与启动说明架设 `accordbible-agent-server`（默认端口 `33378`，首次启动自动建立工作区并下载圣经数据库），或参阅 [远程代理服务器配置指南](remote_agent_server.md)。
   - **已在使用 `remote-agent-server-client-app`（端口 `9420`）？** 直接将 `~/accordbible/agentic-workspace` 加入现有服务器的工作区列表即可，无需另开第二台服务器。
2. **在同心圣经网页版连接**：
   - 打开 **设置（齿轮图标）→ Bring Your Own Agents**。
   - **最快方式：** 将 **`Pairing URI`**（`agentapp://connect?url=...&token=...`）粘贴至 **Paste Pairing URI** 并点击 **Import URI**。
   - **手动输入：** 填入 **Remote Agent Server URL** 与 **Remote Agent Token**，点击 **Test & Load** 并选择 **Remote Workspace**（默认自动选择 `accordbible`）。
   - 点击**保存**即可使用。

---

## 使用代理标签页

- **后端、角色与技能**：从左上角菜单切换 AI CLI，点击 **调整（`tune`）** 选择角色（Persona）与技能（Skill）。
- **快速查询（`⋮ 更多` 菜单与 `/` 指令）**：点击顶部工具栏最右侧的 **⋮（更多）** 按钮，或在输入框输入 `/`，即可快速执行 `/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`、`/analysis`、`/testimony` 以及 `/update-agents` 等技能。
- **引用与建议**：输入框上方的图标按钮可快速 **引用选中文本**（`format_quote`）、**引用本节经文**（`menu_book`）、打开 **建议提示**（`auto_awesome`）并切换 **自动滚动（Auto-scroll）**。
- **已保存研究（`folder`）**：浏览、筛选、新建、编辑、重命名、删除与导出工作区文件（`studies/`、`preferences/`、`images/`、`export/`、`bibles/`、`notes/`），按最新修改时间排序。
- **智能链接**：点击经文链接直接跳转至圣经窗格；点击代理生成的 `.md` 研经文档或图片则在内置阅读器中直接打开。

---

## 相关说明

- **[自带代理 / 远程代理服务器配置指南](remote_agent_server.md)**
- **[AccordBible Agents 服务器项目（`accordbible/agents`）](https://github.com/accordbible/agents)**
- **[技术架构与令牌访问控制说明（英文）](../../english/agents/accordbible_agents.md)**
