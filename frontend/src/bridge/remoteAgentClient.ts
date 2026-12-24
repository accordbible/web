// Unified REST + WebSocket client speaking the remote-agent-server-client-app /
// accordbible/agents server protocol (/health, /api/server, /api/workspaces/:ws/*, /events).

export interface RemoteAgentConfig {
  url: string
  token: string
  workspace: string
}

export interface RemoteWorkspaceSummary {
  id: string
  name: string
  description?: string
  icon?: string
  color?: string
  defaultBackend?: string
  readOnly?: boolean
}

export interface RemoteServerInfo {
  name: string
  version: string
  backends: { id: string; label: string; available: boolean }[]
  workspaces: RemoteWorkspaceSummary[]
}

interface RemoteTreeNode {
  id?: string
  label?: string
  dir?: boolean
  name?: string
  path?: string
  isDir?: boolean
  readOnly?: boolean
  children?: RemoteTreeNode[]
}

interface RemoteTreeResponse {
  workspaceId: string
  rootPath?: string
  readOnly?: boolean
  nodes: RemoteTreeNode[]
}

interface RemoteFileDoc {
  path: string
  name: string
  kind: string
  text?: string
  dataUrl?: string
  content?: string
  size?: number
  modTime?: number
  readOnly?: boolean
  rawUrl?: string
}

export interface AccordWorkspaceNode {
  id: string
  label: string
  dir?: boolean
  children?: AccordWorkspaceNode[]
}

export interface AccordWorkspaceDoc {
  kind: string
  name: string
  text: string
  image: string
  path: string
}

export function normalizeBaseURL(url: string): string {
  return String(url || '').trim().replace(/\/+$/, '')
}

export function parsePairingURI(raw: string): { name: string; url: string; token: string } | null {
  const trimmed = String(raw || '').trim()
  if (!trimmed) return null
  try {
    const u = new URL(trimmed)
    const targetUrl = u.searchParams.get('url') || ''
    if (!targetUrl) return null
    return {
      name: u.searchParams.get('name') || new URL(targetUrl).hostname,
      url: normalizeBaseURL(targetUrl),
      token: u.searchParams.get('token') || '',
    }
  } catch {
    return null
  }
}

function authHeaders(token: string, json = false): Record<string, string> {
  const headers: Record<string, string> = {}
  if (json) headers['Content-Type'] = 'application/json'
  const t = String(token || '').trim()
  if (t) headers['Authorization'] = `Bearer ${t}`
  return headers
}

async function fetchRemoteJSON<T>(
  baseURL: string,
  token: string,
  path: string,
  init: RequestInit = {},
  timeoutMs = 15000
): Promise<T> {
  const base = normalizeBaseURL(baseURL)
  const controller = new AbortController()
  const timer = timeoutMs > 0 ? window.setTimeout(() => controller.abort(), timeoutMs) : undefined
  try {
    const resp = await fetch(`${base}${path}`, {
      ...init,
      headers: {
        ...authHeaders(token, Boolean(init.body)),
        ...(init.headers as Record<string, string> | undefined),
      },
      signal: init.signal || controller.signal,
    })
    const text = await resp.text()
    let data: any = null
    try {
      data = text ? JSON.parse(text) : null
    } catch {
      throw new Error(`Invalid remote agent response (${resp.status}): ${text.slice(0, 160)}`)
    }
    if (!resp.ok) {
      throw new Error(data?.error || `Remote agent HTTP ${resp.status}`)
    }
    if (data && typeof data === 'object' && 'error' in data && data.error && !('ok' in data && data.ok)) {
      throw new Error(String(data.error))
    }
    return data as T
  } finally {
    if (timer !== undefined) window.clearTimeout(timer)
  }
}

export async function fetchRemoteServerInfo(baseURL: string, token: string): Promise<RemoteServerInfo> {
  return fetchRemoteJSON<RemoteServerInfo>(baseURL, token, '/api/server', { method: 'GET' }, 10000)
}

export function buildRemoteRawFileURL(baseURL: string, token: string, workspaceId: string, relPath: string, download = false): string {
  const base = normalizeBaseURL(baseURL)
  const params = new URLSearchParams({ path: relPath })
  if (download) params.set('download', '1')
  const t = String(token || '').trim()
  if (t) params.set('token', t)
  return `${base}/api/workspaces/${encodeURIComponent(workspaceId)}/raw?${params.toString()}`
}

export function buildRemoteEventsWSURL(baseURL: string, token: string): string {
  const u = new URL(normalizeBaseURL(baseURL))
  u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:'
  u.pathname = u.pathname.replace(/\/+$/, '') + '/events'
  const t = String(token || '').trim()
  if (t) u.searchParams.set('token', t)
  return u.toString()
}

// Per-browser-tab stable ID so multiple open AccordBible tabs run concurrently on the server.
const TAB_ID = (() => {
  try {
    const key = 'accordbible_remote_tab_id'
    let id = sessionStorage.getItem(key)
    if (!id) {
      id = 'web-' + Math.random().toString(36).slice(2, 10)
      sessionStorage.setItem(key, id)
    }
    return id
  } catch {
    return 'web-default'
  }
})()

const serverInfoCache = new Map<string, { info: RemoteServerInfo; at: number }>()

export function clearRemoteServerCache(): void {
  serverInfoCache.clear()
}

async function resolveWorkspaceId(cfg: RemoteAgentConfig): Promise<string> {
  const preferred = String(cfg.workspace || '').trim()
  if (preferred) return preferred

  const cacheKey = `${normalizeBaseURL(cfg.url)}|${cfg.token}`
  const cached = serverInfoCache.get(cacheKey)
  let info: RemoteServerInfo
  if (cached && Date.now() - cached.at < 30000) {
    info = cached.info
  } else {
    info = await fetchRemoteServerInfo(cfg.url, cfg.token)
    serverInfoCache.set(cacheKey, { info, at: Date.now() })
  }
  const list = info.workspaces || []
  const accord = list.find((w) => w.id === 'accordbible')
  if (accord) return accord.id
  if (list.length > 0) return list[0].id
  return 'accordbible'
}

function convertTreeNodes(nodes: RemoteTreeNode[] | undefined): AccordWorkspaceNode[] {
  if (!Array.isArray(nodes)) return []
  return nodes.map((n) => {
    const id = n.id || n.path || ''
    const label = n.label || n.name || id.split('/').pop() || id
    const isDir = Boolean(n.dir ?? n.isDir)
    return {
      id,
      label,
      ...(isDir ? { dir: true, children: convertTreeNodes(n.children) } : {}),
    }
  })
}

function convertFileDoc(cfg: RemoteAgentConfig, wsId: string, doc: RemoteFileDoc): AccordWorkspaceDoc {
  const lower = String(doc.name || doc.path || '').toLowerCase()
  const textBody = doc.text ?? doc.content ?? ''
  if (doc.kind === 'image' || /\.(png|jpe?g|gif|webp|svg)$/.test(lower)) {
    return {
      kind: 'image',
      name: doc.name,
      text: '',
      image: doc.dataUrl || buildRemoteRawFileURL(cfg.url, cfg.token, wsId, doc.path, false),
      path: doc.path,
    }
  }
  if (lower.endsWith('.docx') || doc.kind === 'pdf' || doc.kind === 'binary') {
    return {
      kind: lower.endsWith('.docx') ? 'docx' : 'md',
      name: doc.name,
      text: textBody,
      image: '',
      path: doc.path,
    }
  }
  return {
    kind: 'md',
    name: doc.name,
    text: textBody,
    image: '',
    path: doc.path,
  }
}

function looksLikeFileLink(s: string): boolean {
  const raw = String(s || '').trim()
  if (!raw) return false
  const lower = raw.toLowerCase()
  if (lower.includes('://') && !lower.startsWith('file:')) return false
  return /\.(md|markdown|png|jpe?g|gif|webp|svg|docx|pdf|csv|tsv|json|txt|py|go|ts|js|yaml|yml)([?#].*)?$/.test(lower)
}

function normalizeLinkPath(href: string): string {
  let s = String(href || '').trim().replace(/^["']|["']$/g, '')
  if (s.toLowerCase().startsWith('file://')) {
    try {
      s = decodeURIComponent(new URL(s).pathname)
    } catch {
      s = s.replace(/^file:\/\//i, '')
    }
  } else {
    s = s.split(/[?#]/)[0]
    try {
      s = decodeURIComponent(s)
    } catch {
      // keep raw
    }
  }
  return s.replace(/^\.\//, '')
}

/**
 * Executes an AccordBible AI or Workspace RPC against a unified remote agent server
 * (`accordbible/agents` or `remote-agent-server-client-app`).
 */
export async function executeRemoteAgentMethod<T = any>(
  cfg: RemoteAgentConfig,
  method: string,
  args: any[],
  resolveScriptureFallback: (href: string, label: string) => Promise<any>
): Promise<T> {
  const wsId = await resolveWorkspaceId(cfg)
  const wsEnc = encodeURIComponent(wsId)

  switch (method) {
    case 'GetAgentBackends': {
      return (await fetchRemoteJSON(cfg.url, cfg.token, `/api/workspaces/${wsEnc}/backends`, { method: 'GET' })) as T
    }
    case 'GetWorkspaceBackends': {
      const list = await fetchRemoteJSON<{ id: string; label: string; available: boolean }[]>(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/backends`,
        { method: 'GET' }
      )
      const out: Record<string, string> = {}
      for (const b of list || []) {
        if (b.available) out[b.id] = b.label
      }
      return out as T
    }
    case 'GetAgentCatalog': {
      const backend = String(args[0] || 'agy')
      return (await fetchRemoteJSON(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/catalog?backend=${encodeURIComponent(backend)}`,
        { method: 'GET' }
      )) as T
    }
    case 'RunAgentLookup': {
      const query = String(args[0] || '')
      try {
        return (await fetchRemoteJSON(
          cfg.url,
          cfg.token,
          `/api/workspaces/${wsEnc}/lookup`,
          {
            method: 'POST',
            body: JSON.stringify({ query }),
          },
          60000
        )) as T
      } catch {
        // Generic remote-agent-server-client-app servers don't implement /lookup:
        // return direct:false so the slash command goes to the remote CLI agent.
        return { direct: false, text: '' } as unknown as T
      }
    }
    case 'StreamWorkspacePrompt': {
      const [streamId, backend, prompt, persona, skill] = args
      await fetchRemoteJSON(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/chat/stream`,
        {
          method: 'POST',
          body: JSON.stringify({
            streamId: String(streamId || ''),
            tabId: TAB_ID,
            backend: String(backend || 'agy'),
            prompt: String(prompt || ''),
            persona: String(persona || 'Auto'),
            skill: String(skill || 'Auto'),
          }),
        },
        0 // no timeout for streaming turns
      )
      return undefined as unknown as T
    }
    case 'CancelAIChat': {
      await fetchRemoteJSON(cfg.url, cfg.token, `/api/workspaces/${wsEnc}/chat/cancel`, {
        method: 'POST',
        body: JSON.stringify({ tabId: TAB_ID }),
      })
      return undefined as unknown as T
    }
    case 'ClearAgentSession': {
      const backend = String(args[0] || '')
      await fetchRemoteJSON(cfg.url, cfg.token, `/api/workspaces/${wsEnc}/chat/clear`, {
        method: 'POST',
        body: JSON.stringify({ tabId: TAB_ID, backend }),
      })
      return undefined as unknown as T
    }
    case 'ListWorkspaceFiles': {
      const tree = await fetchRemoteJSON<RemoteTreeResponse>(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/files`,
        { method: 'GET' },
        20000
      )
      return convertTreeNodes(tree?.nodes) as unknown as T
    }
    case 'ReadWorkspaceFile':
    case 'ReadAgentFileLink': {
      const rel = normalizeLinkPath(String(args[0] || ''))
      const q = new URLSearchParams({ path: rel }).toString()
      const doc = await fetchRemoteJSON<RemoteFileDoc>(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/file?${q}`,
        { method: 'GET' },
        20000
      )
      return convertFileDoc(cfg, wsId, doc) as unknown as T
    }
    case 'ResolveAgentLink': {
      const href = String(args[0] || '')
      const label = String(args[1] || '')
      const trimmedHref = href.trim()
      if (/^(https?:\/\/|mailto:|\/\/)/i.test(trimmedHref)) {
        return { kind: 'url', url: trimmedHref.startsWith('//') ? 'https:' + trimmedHref : trimmedHref } as unknown as T
      }
      // 1. Scripture link first ONLY when href itself is not a file link
      if (!looksLikeFileLink(href) && !looksLikeFileLink(label)) {
        try {
          const ref = await resolveScriptureFallback(href, label)
          if (ref && (ref.kind === 'bible' || ref.kind === 'url')) {
            return ref as T
          }
        } catch {
          // fall through to file check
        }
      }
      // 2. Remote workspace file link (try href first, then label fallback)
      const candidates: string[] = []
      if (looksLikeFileLink(href)) candidates.push(href)
      if (looksLikeFileLink(label) && label !== href) candidates.push(label)
      if (!candidates.length && trimmedHref) candidates.push(trimmedHref)
      let lastErr: any = null
      for (const candidate of candidates) {
        try {
          const rel = normalizeLinkPath(candidate)
          const q = new URLSearchParams({ path: rel }).toString()
          const doc = await fetchRemoteJSON<RemoteFileDoc>(
            cfg.url,
            cfg.token,
            `/api/workspaces/${wsEnc}/file?${q}`,
            { method: 'GET' },
            20000
          )
          const converted = convertFileDoc(cfg, wsId, doc)
          return {
            kind: 'file',
            file_kind: converted.kind,
            name: converted.name,
            text: converted.text,
            image: converted.image,
            path: converted.path,
          } as unknown as T
        } catch (err) {
          lastErr = err
        }
      }
      throw lastErr || new Error('file not found')
    }
    case 'SaveWorkspaceFile': {
      const rel = String(args[0] || '')
      const content = String(args[1] || '')
      await fetchRemoteJSON(cfg.url, cfg.token, `/api/workspaces/${wsEnc}/file`, {
        method: 'PUT',
        body: JSON.stringify({ path: rel, content, expectedModTime: 0 }),
      })
      return undefined as unknown as T
    }
    case 'DeleteWorkspaceFile': {
      const rel = String(args[0] || '')
      const q = new URLSearchParams({ path: rel }).toString()
      await fetchRemoteJSON(cfg.url, cfg.token, `/api/workspaces/${wsEnc}/file?${q}`, {
        method: 'DELETE',
      })
      return undefined as unknown as T
    }
    case 'RenameWorkspaceFile': {
      const oldPath = String(args[0] || '')
      const newPath = String(args[1] || '')
      const res = await fetchRemoteJSON<{ ok: boolean; path: string }>(
        cfg.url,
        cfg.token,
        `/api/workspaces/${wsEnc}/file/rename`,
        {
          method: 'POST',
          body: JSON.stringify({ oldPath, newPath }),
        }
      )
      return (res?.path || newPath) as unknown as T
    }
    case 'ExportWorkspaceFile': {
      const rel = normalizeLinkPath(String(args[0] || ''))
      const dlUrl = buildRemoteRawFileURL(cfg.url, cfg.token, wsId, rel, true)
      const a = document.createElement('a')
      a.href = dlUrl
      a.download = rel.split('/').pop() || 'export'
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      return dlUrl as unknown as T
    }
    case 'RevealWorkspaceFile':
      return undefined as unknown as T
    default:
      throw new Error(`Unsupported remote agent method: ${method}`)
  }
}
