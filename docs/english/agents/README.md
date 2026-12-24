# AccordBible Agents (Web)

**AccordBible Agents** brings signed-in AI CLI agents (**Antigravity `agy`**, **Claude Code `claude`**, **Grok Build `grok`**, **Codex `codex`**), personas, skills, instant `/` Scripture lookups, and a workspace file browser (`studies/`, `preferences/`, `images/`, `notes/`, `export/`, `bibles/`) directly into **AccordBible Web**.

---

## Two Ways to Use Agents on AccordBible Web

AccordBible Web supports **two independent agent modes**. Choose whichever fits your setup:

### Option 1: Web Server Built-in Agents
Use the AI CLIs hosted directly on the AccordBible Web server—no extra server setup needed on your computer:

- **With a Custom Access Token**: Ask the web server administrator for a **Custom Access Token** and enter it in **Settings → Custom Access Token**. This unlocks the server's configured custom agents inside a dedicated isolated workspace (`~/accordbible/agentic-workspace-custom/`).
- **With a Developer Access Token**: Enter the **Developer Access Token** in **Settings → Developer Access Token** to unlock full server-hosted agents inside the developer workspace (`~/accordbible/agentic-workspace/`). *(If both tokens are entered, Developer Access takes precedence.)*
- **Self-Hosted Local Open Mode**: If you run `accordbible-web` locally on `localhost` or a trusted LAN with both tokens left empty, built-in agents are enabled automatically without entering any token.

> **Important:** Make sure **Bring Your Own Agents → Remote Agent Server URL** is **empty** if you want to use the web server's built-in agents. Clearing the URL and clicking **Save** immediately switches back to built-in server agents.

---

### Option 2: Bring Your Own Agents (Remote Agent Server)
Don't have a Custom or Developer Access Token on a public AccordBible Web site—or prefer to run your own AI CLIs and keep all generated study files on your own computer/server?

Use **Settings → Bring Your Own Agents** to connect your browser **directly** to your own Remote Agent Server (no Developer or Custom Access Token is required on the web host):

1. **Get or set up a Remote Agent Server**:
   - **Already have a Pairing URI?** Ask your server owner/developer for the `agentapp://connect?...` Pairing URI (or Server URL + Token).
   - **Set up your own server *(Recommended)*:** Follow the installation and startup guide at **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** (`accordbible-agent-server`, default port `33378`, automatic workspace & Bible database setup) — or read our [Bring Your Own Agents Setup Guide](remote_agent_server.md).
   - **Already running `remote-agent-server-client-app` (port `9420`)?** Simply add `~/accordbible/agentic-workspace` to your existing server's workspace list—no second server is needed.
2. **Connect in AccordBible Web**:
   - Open **Settings (gear icon) → Bring Your Own Agents**.
   - **Fastest:** Paste the **`Pairing URI`** (`agentapp://connect?url=...&token=...`) into **Paste Pairing URI** and click **Import URI**.
   - **Manual:** Enter **Remote Agent Server URL** and **Remote Agent Token**, click **Test & Load**, and select your **Remote Workspace** (`accordbible` is selected automatically).
   - Click **Save**.

---

## Using the AccordBible Agents Tab

- **Backend, Persona & Skill**: Pick your AI CLI from the top-left selector and click **Tune (`tune`)** to choose a Persona and Skill.
- **Quick Lookups (`⋮ More` Menu & `/` Commands)**: Click the top-right **⋮ (More)** button—or type `/` in the input box—for instant Bible lookups (`/bible`, `/commentary`, `/xrefs`, `/lexicon`, `/morphology`, `/interlinear`, `/original`, `/search`, `/summary`, `/analysis`, `/testimony`) and skills such as `/update-agents`.
- **Quote & Suggestions**: Use the compact icon buttons above the prompt box to **Quote highlight** (`format_quote`), **Quote this verse** (`menu_book`), or open **Suggestion** (`auto_awesome`) presets, plus toggle **Auto-scroll**.
- **Saved Studies (`folder`)**: Browse, filter, create, edit, rename, delete, and export workspace files (`studies/`, `preferences/`, `images/`, `export/`, `bibles/`, `notes/`), with folders and items sorted by most recently modified.
- **Smart Links**: Clicking Bible references opens them in the Bible pane; clicking generated `.md` studies or images opens them directly in the workspace reader.

---

## More Documentation

- **[Bring Your Own Agents / Remote Agent Server Setup](remote_agent_server.md)**
- **[AccordBible Agents Server Repo (`accordbible/agents`)](https://github.com/accordbible/agents)**
- **[Technical Architecture & Token Gating Reference](accordbible_agents.md)**
