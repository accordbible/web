// Multi-tenant Web bridge for AccordBible Web:
// - User preferences live in browser localStorage (never written to server disk)
// - Notes live in browser IndexedDB + per-user Google Drive OAuth sync
// - Per-request custom_token, agent_token, and rendering settings sent via HTTP headers
import { handleLocalNotesRPC, initNotesAutoSync } from './notesIdb'
import {
  buildRemoteEventsWSURL,
  clearRemoteServerCache,
  executeRemoteAgentMethod,
  type RemoteAgentConfig,
} from './remoteAgentClient'

export const isWebMode = true

declare global {
  interface Window {
    emitEvent?: (name: string, args: any[]) => void
  }
}

const SETTINGS_KEY = 'accordbible_web_settings_v1'
const CUSTOM_TOKEN_KEY = 'accordbible_web_custom_token'
const AGENT_TOKEN_KEY = 'accordbible_web_agent_token'

export function getStoredCustomToken(): string {
  try {
    return localStorage.getItem(CUSTOM_TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export function setStoredCustomToken(tok: string): void {
  try {
    const clean = tok.trim()
    if (clean) localStorage.setItem(CUSTOM_TOKEN_KEY, clean)
    else localStorage.removeItem(CUSTOM_TOKEN_KEY)
    reconnectEventsWS()
  } catch {
    // ignore storage errors
  }
}

export function getStoredAgentToken(): string {
  try {
    return localStorage.getItem(AGENT_TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export function setStoredAgentToken(tok: string): void {
  try {
    const clean = tok.trim()
    if (clean) localStorage.setItem(AGENT_TOKEN_KEY, clean)
    else localStorage.removeItem(AGENT_TOKEN_KEY)
    reconnectEventsWS()
  } catch {
    // ignore storage errors
  }
}

function loadLocalSettings(): Record<string, any> | null {
  try {
    const raw = localStorage.getItem(SETTINGS_KEY)
    if (!raw) return null
    return JSON.parse(raw)
  } catch {
    return null
  }
}

function saveLocalSettings(obj: Record<string, any>): void {
  try {
    localStorage.setItem(SETTINGS_KEY, JSON.stringify(obj))
  } catch {
    // ignore quota errors
  }
}

const AGENT_RPC_METHODS = new Set([
  'GetWorkspaceBackends',
  'GetAgentBackends',
  'GetAgentCatalog',
  'ClearAgentSession',
  'StreamWorkspacePrompt',
  'CancelAIChat',
  'ListWorkspaceFiles',
  'ReadWorkspaceFile',
  'ReadAgentFileLink',
  'ResolveAgentLink',
  'SaveWorkspaceFile',
  'DeleteWorkspaceFile',
  'RenameWorkspaceFile',
  'RevealWorkspaceFile',
  'ExportWorkspaceFile',
])

function getRemoteAgentConfig(): RemoteAgentConfig {
  const s = loadLocalSettings()
  const url = String(s?.remote_agent_url || '').trim().replace(/\/+$/, '')
  const token = String(s?.remote_agent_token || '').trim()
  const workspace = String(s?.remote_agent_workspace || '').trim()
  return { url, token, workspace }
}

function encodeSettingsHeader(s: Record<string, any> | null): string {
  if (!s) return ''
  // Only transmit backend-relevant rendering/query settings in the compact header.
  const slim: Record<string, any> = {
    ui_language: s.ui_language,
    hebrew_lexicon: s.hebrew_lexicon,
    greek_lexicon: s.greek_lexicon,
    opb_ot_trans1: s.opb_ot_trans1,
    opb_ot_trans2: s.opb_ot_trans2,
    opb_nt_trans1: s.opb_nt_trans1,
    opb_nt_trans2: s.opb_nt_trans2,
    odb_ot_trans: s.odb_ot_trans,
    odb_nt_trans: s.odb_nt_trans,
    arlxx_par_trans1: s.arlxx_par_trans1,
    arlxx_par_trans2: s.arlxx_par_trans2,
    arlxx_par_a_trans1: s.arlxx_par_a_trans1,
    arlxx_par_a_trans2: s.arlxx_par_a_trans2,
    verses_limit: s.verses_limit,
    lxx_pair_min_conf: s.lxx_pair_min_conf,
  }
  try {
    const bytes = new TextEncoder().encode(JSON.stringify(slim))
    let bin = ''
    for (const b of bytes) bin += String.fromCharCode(b)
    return btoa(bin)
  } catch {
    return ''
  }
}

export interface WebCapabilities {
  is_web: boolean
  local_open_mode?: boolean
  custom_authorized: boolean
  agent_enabled: boolean
  agent_authorized: boolean
  google_configured: boolean
  google_connected: boolean
  google_redirect_uri: string
}

let serverLocalOpenMode = false

export async function fetchWebCapabilities(): Promise<WebCapabilities> {
  const headers: Record<string, string> = {}
  const cTok = getStoredCustomToken()
  const aTok = getStoredAgentToken()
  if (cTok) headers['X-AccordBible-Custom-Token'] = cTok
  if (aTok) headers['X-AccordBible-Agent-Token'] = aTok
  const res = await fetch('/api/web/capabilities', { headers, credentials: 'include' })
  const caps = await res.json()
  serverLocalOpenMode = !!caps?.local_open_mode
  return caps
}

export function getServerBaseUrl(): string {
  return window.location.origin
}

export async function initBridge(): Promise<string> {
  // Accept optional ?custom_token=... or ?token=... in URL once and store in localStorage.
  try {
    const params = new URLSearchParams(window.location.search)
    const tok = params.get('custom_token') || params.get('token')
    if (tok) setStoredCustomToken(tok)
  } catch {
    // ignore
  }
  try {
    await fetchWebCapabilities()
  } catch {
    // ignore
  }
  reconnectEventsWS()
  return window.location.origin
}

type EventCb = (...args: any[]) => void
const eventListeners = new Map<string, Set<EventCb>>()
let ws: WebSocket | null = null
let wsReconnectTimer: number | null = null

function dispatchLocalEvent(eventName: string, ...args: any[]) {
  const set = eventListeners.get(eventName)
  if (!set) return
  for (const cb of Array.from(set)) {
    try {
      cb(...args)
    } catch {
      // ignore listener errors
    }
  }
}

function reconnectEventsWS() {
  if (wsReconnectTimer !== null) {
    window.clearTimeout(wsReconnectTimer)
    wsReconnectTimer = null
  }
  if (ws) {
    try {
      ws.close()
    } catch {
      // ignore
    }
    ws = null
  }
  const remote = getRemoteAgentConfig()
  const agentTok = getStoredAgentToken()
  const customTok = getStoredCustomToken()
  let url = ''
  if (remote.url) {
    // User configured their own Remote Agent Server (accordbible/agents or remote-agent-server-client-app):
    // connect directly from the browser (no Developer Access Token needed, zero SSRF on the web server).
    try {
      url = buildRemoteEventsWSURL(remote.url, remote.token)
    } catch {
      return
    }
  } else if (agentTok) {
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    url = `${proto}//${window.location.host}/events?agent_token=${encodeURIComponent(agentTok)}`
  } else if (customTok) {
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    url = `${proto}//${window.location.host}/events?custom_token=${encodeURIComponent(customTok)}`
  } else if (serverLocalOpenMode) {
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    url = `${proto}//${window.location.host}/events`
  } else {
    return // WebSocket is only needed when a Remote Agent Server, access token, or local open mode is active.
  }
  try {
    const sock = new WebSocket(url)
    ws = sock
    sock.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data)
        if (!msg?.event) return
        if (msg.event === 'workspace:event' && msg.payload && typeof msg.payload === 'object') {
          // Unified remote-agent-server-client-app / accordbible/agents payload shape
          const p = msg.payload
          dispatchLocalEvent('workspace:event', {
            id: p.streamId || p.id || '',
            kind: p.kind || '',
            content: p.content || '',
          })
          return
        }
        const args = Array.isArray(msg.args) ? msg.args : [msg.args]
        dispatchLocalEvent(msg.event, ...args)
      } catch {
        // ignore
      }
    }
    sock.onclose = () => {
      if (ws === sock) {
        ws = null
        if (getRemoteAgentConfig().url || getStoredAgentToken() || getStoredCustomToken() || serverLocalOpenMode) {
          wsReconnectTimer = window.setTimeout(reconnectEventsWS, 3000)
        }
      }
    }
  } catch {
    // ignore
  }
}

const exportMethods = new Set([
  'ExportTXT',
  'ExportMarkdown',
  'ExportDOCX',
  'ExportXLSX',
  'ExportJourneyPNG',
  'ExportTimeline',
  'ExportWorkspaceFile',
])

function triggerBrowserDownload(urlPath: string) {
  if (!urlPath || !urlPath.startsWith('/exports/')) return
  const a = document.createElement('a')
  a.href = urlPath
  a.download = urlPath.split('/').pop() || 'export'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}

export async function callGo<T = any>(method: string, ...args: any[]): Promise<T> {
  // 1. Browser-local settings (never persisted on server).
  if (method === 'SaveSettings') {
    const prevRemote = getRemoteAgentConfig()
    const obj = args[0] && typeof args[0] === 'object' ? args[0] : {}
    saveLocalSettings(obj)
    const nextRemote = getRemoteAgentConfig()
    if (
      prevRemote.url !== nextRemote.url ||
      prevRemote.token !== nextRemote.token ||
      prevRemote.workspace !== nextRemote.workspace
    ) {
      clearRemoteServerCache()
      reconnectEventsWS()
    }
    return undefined as unknown as T
  }
  if (method === 'ResetSettings') {
    const prev = loadLocalSettings() || {}
    const kept = ['bookmarks', 'reading_history', 'verse_highlights', 'reading_plan_completed', 'multitool_custom_presets']
    const base = await rpcFetch<Record<string, any>>('GetSettings', [])
    for (const k of kept) {
      if (prev[k] !== undefined) base[k] = prev[k]
    }
    saveLocalSettings(base)
    return base as T
  }
  if (method === 'GetSettings') {
    const serverDefaults = await rpcFetch<Record<string, any>>('GetSettings', [])
    const local = loadLocalSettings()
    if (!local) {
      saveLocalSettings(serverDefaults)
      return serverDefaults as T
    }
    return { ...serverDefaults, ...local } as T
  }

  // 2. Web-native actions.
  if (method === 'OpenExternalURL') {
    const u = String(args[0] || '')
    if (u) window.open(u, '_blank', 'noopener,noreferrer')
    return undefined as unknown as T
  }
  if (method === 'SetFullscreen') {
    const on = !!args[0]
    try {
      if (on && !document.fullscreenElement) await document.documentElement.requestFullscreen()
      else if (!on && document.fullscreenElement) await document.exitFullscreen()
    } catch {
      // ignore
    }
    return undefined as unknown as T
  }
  if (method === 'TakePendingDeepLink') {
    const qs = window.location.search
    if (qs && qs.length > 1) {
      return await rpcFetch<T>('ParseDeepLink', [qs])
    }
    return null as unknown as T
  }

  // 3. Server-managed data actions (no client-side downloads in web mode).
  if (method === 'PrepareLibrary') {
    return { downloaded: 0, upgraded: 0, skipped: 0, errors: [] } as unknown as T
  }
  if (method === 'ListBibleAudio' || method === 'ListInstallableModules') {
    return [] as unknown as T
  }

  // 4. Browser IndexedDB Notes + Per-User Google Drive OAuth Sync.
  const localNotes = await handleLocalNotesRPC(method, args, (ev, payload) => dispatchLocalEvent(ev, payload))
  if (localNotes.handled) {
    return localNotes.result as T
  }

  // 5. Browser-direct Remote Agent Server (accordbible/agents or remote-agent-server-client-app).
  const remote = getRemoteAgentConfig()
  if (remote.url) {
    if (method === 'RunAgentLookup') {
      // Try AccordBible Web's local retriever if authorized; otherwise fall back to the remote CLI agent.
      try {
        return await rpcFetch<T>('RunAgentLookup', args)
      } catch {
        return { direct: false, text: '' } as unknown as T
      }
    }
    if (AGENT_RPC_METHODS.has(method)) {
      return await executeRemoteAgentMethod<T>(remote, method, args, (href, label) =>
        rpcFetch('ResolveScriptureLink', [href, label])
      )
    }
  }

  // 6. Stateless multi-tenant Go RPC.
  const res = await rpcFetch<T>(method, args)
  if (exportMethods.has(method) && typeof res === 'string' && res.startsWith('/exports/')) {
    triggerBrowserDownload(res)
  }
  return res
}

async function rpcFetch<T>(method: string, args: any[]): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  const cTok = getStoredCustomToken()
  const aTok = getStoredAgentToken()
  if (cTok) headers['X-AccordBible-Custom-Token'] = cTok
  if (aTok) headers['X-AccordBible-Agent-Token'] = aTok
  const settingsHdr = encodeSettingsHeader(loadLocalSettings())
  if (settingsHdr) headers['X-AccordBible-Settings'] = settingsHdr

  const res = await fetch(`/rpc/${encodeURIComponent(method)}`, {
    method: 'POST',
    headers,
    credentials: 'include',
    body: JSON.stringify(args),
  })
  const data = await res.json().catch(() => ({ error: `HTTP ${res.status}` }))
  if (data && typeof data === 'object' && 'error' in data && data.error) {
    throw new Error(String(data.error))
  }
  return data?.result as T
}

export function onGoEvent(eventName: string, cb: EventCb): () => void {
  let set = eventListeners.get(eventName)
  if (!set) {
    set = new Set()
    eventListeners.set(eventName, set)
  }
  set.add(cb)
  return () => {
    set?.delete(cb)
  }
}

export function setWindowTitle(title: string): void {
  document.title = title
}

// Start automatic Google Drive notes sync shortly after load (no-op if not connected).
if (typeof window !== 'undefined') {
  window.setTimeout(() => {
    initNotesAutoSync((ev, payload) => dispatchLocalEvent(ev, payload))
  }, 1500)
}
