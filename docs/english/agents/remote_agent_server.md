# Remote Agent Server Setup Guide (Bring Your Own Agents)

AccordBible Web supports **Bring Your Own Agents** directly from your browser—meaning you can connect to your own local or remote agent server without needing a Developer Access Token on the web host.

Supported servers (both use the same unified REST + WebSocket protocol):

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *(Recommended — default port `33378`)*:
   - Standalone Go server (`accordbible-agent-server`) with built-in AccordBible workspace & Bible database auto-setup (`~/accordbible/agentic-workspace/` and `~/accordbible/data/`) and an embedded Web/PWA UI.
   - Uses `ACCORDBIBLE_AGENT_SERVER_*` environment variables so it runs cleanly alongside `remote-agent-server-client-app` on the same machine.
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *(default port `9420`)*:
   - If you already run `agent-server`, simply add `~/accordbible/agentic-workspace` to your existing server's workspace list—no second server is needed.

---

## Step 1: Start the Standalone AccordBible Agent Server

On your Mac, Linux PC, or cloud VM (with Go 1.23+ and at least one signed-in AI CLI installed):

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

Or with a fixed token and custom port:

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

On first run, `accordbible-agent-server` prints a **`Pairing URI:`** (`agentapp://connect?...`) in the terminal.

---

## Step 2: Connect from AccordBible Web

1. Open **AccordBible Web → Settings (gear icon) → Bring Your Own Agents**.
2. **Fastest option:** Paste the **`Pairing URI:`** into **Paste Pairing URI** and click **Import URI**.
3. **Manual option:** Enter:
   - **Remote Agent Server URL:** e.g. `http://127.0.0.1:33378` (same machine), `http://192.168.1.50:33378` (LAN), `http://100.x.y.z:33378` (Tailscale), or `https://agent.yourdomain.com`
   - **Remote Agent Token:** matching `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - Click **Test & Load** to verify the connection and pick a **Remote Workspace** (defaults to `accordbible`).
4. Click **Save**.

All agent requests, live `/events` WebSocket streaming, and workspace file tree operations (`studies/`, `images/`, etc.) now flow directly from your browser to your own server, while clicking scripture links in replies still opens the Bible pane via `ResolveScriptureLink`.
