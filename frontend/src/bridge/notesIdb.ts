// Browser-local IndexedDB notes store + per-user Google Drive sync (zero server storage).
// Uses the exact same canonical note paths and Google Drive JSON wire format as
// Desktop and Mobile (internal/notes/notes.go & internal/notes/drive.go):
//   - Verse/Chapter/Book: local "<b>_<c>_<v>.md"  <-> Drive "<b>_<c>_<v>.json"
//   - Notepad:            local "notepad.md"       <-> Drive "topic_notepad.json"
//   - Topic notes:        local "topics/<slug>.md" <-> Drive "topic_<slug>.json"

import { createNotesZip, readNotesZip } from '../utils/notesZip'

export interface LocalNoteRecord {
  path: string
  content: string
  updated_at: number
}

interface SyncBaseline {
  state: Record<string, string>
  last_sync: string
}

const DB_NAME = 'accordbible_notes_v1'
const STORE_NAME = 'notes'
const SYNC_STATE_KEY = 'accordbible_notes_sync_state_v1'
const SAVE_SYNC_DEBOUNCE_MS = 2000
const PERIODIC_SYNC_MS = 60_000

const BCV_KEY_RE = /^\d+_\d+_\d+$/
const LEGACY_VERSE_RE = /^v_(\d+_\d+_\d+)\.md$/
const LEGACY_CHAP_RE = /^c_(\d+_\d+)\.md$/
const LEGACY_BOOK_RE = /^b_(\d+)\.md$/

let dbPromise: Promise<IDBDatabase> | null = null
let driveConnected: boolean | null = null
let autoSyncInterval: number | null = null
let saveDebounceTimer: number | null = null
let syncInFlight = false
let syncPending = false
let visibilityListenerAttached = false
let lastEmitLocal: ((event: string, payload: any) => void) | null = null
let initPromise: Promise<void> | null = null
let migratedLegacy = false

function loadSyncBaseline(): SyncBaseline {
  try {
    const raw = localStorage.getItem(SYNC_STATE_KEY)
    if (!raw) return { state: {}, last_sync: '' }
    const parsed = JSON.parse(raw)
    return {
      state: parsed && typeof parsed.state === 'object' && parsed.state ? parsed.state : {},
      last_sync: typeof parsed?.last_sync === 'string' ? parsed.last_sync : '',
    }
  } catch {
    return { state: {}, last_sync: '' }
  }
}

function saveSyncBaseline(b: SyncBaseline): void {
  try {
    localStorage.setItem(SYNC_STATE_KEY, JSON.stringify(b))
  } catch {
    // ignore storage quota errors
  }
}

function openDB(): Promise<IDBDatabase> {
  if (dbPromise) return dbPromise
  dbPromise = new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        db.createObjectStore(STORE_NAME, { keyPath: 'path' })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
  return dbPromise
}

async function getRecord(path: string): Promise<LocalNoteRecord | undefined> {
  const db = await openDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readonly')
    const req = tx.objectStore(STORE_NAME).get(path)
    req.onsuccess = () => resolve(req.result as LocalNoteRecord | undefined)
    req.onerror = () => reject(req.error)
  })
}

async function putRecord(path: string, content: string, updatedAt = Date.now()): Promise<void> {
  const db = await openDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite')
    if (content.trim() === '') {
      tx.objectStore(STORE_NAME).delete(path)
    } else {
      tx.objectStore(STORE_NAME).put({ path, content, updated_at: updatedAt })
    }
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error)
  })
}

async function deleteRecord(path: string): Promise<void> {
  const db = await openDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite')
    tx.objectStore(STORE_NAME).delete(path)
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error)
  })
}

export async function getAllRecords(): Promise<LocalNoteRecord[]> {
  const db = await openDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readonly')
    const req = tx.objectStore(STORE_NAME).getAll()
    req.onsuccess = () => resolve((req.result as LocalNoteRecord[]) || [])
    req.onerror = () => reject(req.error)
  })
}

function canonicalPath(path: string): string {
  const clean = (path || '').trim()
  let m = LEGACY_VERSE_RE.exec(clean)
  if (m) return `${m[1]}.md`
  m = LEGACY_CHAP_RE.exec(clean)
  if (m) return `${m[1]}_0.md`
  m = LEGACY_BOOK_RE.exec(clean)
  if (m) return `${m[1]}_0_0.md`
  return clean
}

async function migrateLegacyRecordsIfNeeded(): Promise<void> {
  if (migratedLegacy) return
  migratedLegacy = true
  try {
    const all = await getAllRecords()
    for (const rec of all) {
      const target = canonicalPath(rec.path)
      if (target !== rec.path) {
        const existing = await getRecord(target)
        if (!existing || rec.updated_at > existing.updated_at) {
          await putRecord(target, rec.content, rec.updated_at || Date.now())
        }
        await deleteRecord(rec.path)
      }
    }
  } catch {
    // non-fatal
  }
}

function bcvPath(b: number, c: number, v: number): string {
  return `${Number(b) || 0}_${Number(c) || 0}_${Number(v) || 0}.md`
}

function normalizeTopicSlug(rel: string): string {
  let clean = (rel || '').trim()
  clean = clean.replace(/^topic:/i, '')
  clean = clean.replace(/\\/g, '/')
  clean = clean.replace(/^\/+/, '')
  clean = clean.replace(/^notes\/topics\//i, '')
  clean = clean.replace(/^topics\//i, '')
  clean = clean.replace(/\.md$/i, '')
  clean = clean.trim()
  if (!clean || clean.toLowerCase() === 'notepad') return 'notepad'
  return clean
}

function normalizeTopicPath(rel: string): string {
  const slug = normalizeTopicSlug(rel)
  if (slug === 'notepad') return 'notepad.md'
  return `topics/${slug}.md`
}

function topicSnippet(content: string): string {
  const compact = (content || '').replace(/\s+/g, ' ').trim()
  if (compact.length <= 90) return compact
  return compact.slice(0, 90) + '…'
}

function startAutoSyncLoop() {
  if (autoSyncInterval !== null || typeof window === 'undefined') return
  autoSyncInterval = window.setInterval(() => {
    if (!driveConnected || document.visibilityState === 'hidden' || !lastEmitLocal) return
    void syncWithGoogleDrive(lastEmitLocal, { silent: true })
  }, PERIODIC_SYNC_MS)
  if (!visibilityListenerAttached && typeof document !== 'undefined') {
    visibilityListenerAttached = true
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible' && driveConnected && lastEmitLocal) {
        void syncWithGoogleDrive(lastEmitLocal, { silent: true })
      }
    })
  }
}

function stopAutoSyncLoop() {
  if (autoSyncInterval !== null) {
    window.clearInterval(autoSyncInterval)
    autoSyncInterval = null
  }
  if (saveDebounceTimer !== null) {
    window.clearTimeout(saveDebounceTimer)
    saveDebounceTimer = null
  }
  syncPending = false
}

function updateDriveConnected(connected: boolean) {
  driveConnected = connected
  if (connected) startAutoSyncLoop()
  else stopAutoSyncLoop()
}

function scheduleNoteSync(emitLocal: (event: string, payload: any) => void) {
  lastEmitLocal = emitLocal
  if (driveConnected === false) return
  if (saveDebounceTimer !== null) {
    window.clearTimeout(saveDebounceTimer)
  }
  saveDebounceTimer = window.setTimeout(async () => {
    saveDebounceTimer = null
    if (driveConnected === null) {
      await refreshDriveStatus()
    }
    if (driveConnected && lastEmitLocal) {
      void syncWithGoogleDrive(lastEmitLocal, { silent: true })
    }
  }, SAVE_SYNC_DEBOUNCE_MS)
}

async function refreshDriveStatus(): Promise<{ configured: boolean; connected: boolean }> {
  try {
    const res = await fetch('/auth/google/status', { credentials: 'include' })
    const data = await res.json().catch(() => ({}))
    const configured = !!data.configured
    const connected = configured && !!data.connected
    updateDriveConnected(connected)
    return { configured, connected }
  } catch {
    return { configured: false, connected: false }
  }
}

async function countConflictCopies(): Promise<number> {
  try {
    const all = await getAllRecords()
    return all.filter((r) => r.path.startsWith('conflicts/') && r.content.trim()).length
  } catch {
    return 0
  }
}

function buildSyncStatus(configured: boolean, connected: boolean, conflicts = 0) {
  const baseline = loadSyncBaseline()
  let message = ''
  if (!configured) {
    message = 'Google Drive sync is not configured on this server.'
  } else if (!connected) {
    message = 'Sign in to sync your browser notes with Google Drive.'
  } else if (!baseline.last_sync) {
    message = 'Signed in. Notes will sync with Google Drive.'
  } else {
    const d = new Date(baseline.last_sync)
    message = Number.isNaN(d.getTime())
      ? 'Google Drive connected.'
      : `Last sync ${d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })}`
  }
  return {
    configured,
    connected,
    message,
    last_sync: baseline.last_sync,
    conflicts,
  }
}

/**
 * Initializes automatic Google Drive note sync on page load when the user is connected.
 * Mirrors Desktop/Mobile behavior: initial sync on load, 2s debounced sync on save,
 * periodic 1-minute background sync, and sync on tab focus.
 */
export function initNotesAutoSync(emitLocal: (event: string, payload: any) => void): void {
  lastEmitLocal = emitLocal
  if (initPromise || typeof window === 'undefined') return
  initPromise = (async () => {
    await migrateLegacyRecordsIfNeeded()
    const st = await refreshDriveStatus()
    if (st.connected && lastEmitLocal) {
      await syncWithGoogleDrive(lastEmitLocal, { silent: true })
    }
  })()
}

export async function handleLocalNotesRPC(
  method: string,
  args: any[],
  emitLocal: (event: string, payload: any) => void,
): Promise<{ handled: boolean; result?: any }> {
  await migrateLegacyRecordsIfNeeded()

  switch (method) {
    case 'GetNote': {
      const rec = await getRecord(bcvPath(args[0], args[1], args[2]))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveNote': {
      await putRecord(bcvPath(args[0], args[1], args[2]), String(args[3] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'GetVerseNote': {
      const rec = await getRecord(bcvPath(args[0], args[1], args[2]))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveVerseNote': {
      await putRecord(bcvPath(args[0], args[1], args[2]), String(args[3] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'GetChapterNote': {
      const rec = await getRecord(bcvPath(args[0], args[1], 0))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveChapterNote': {
      await putRecord(bcvPath(args[0], args[1], 0), String(args[2] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'GetBookNote': {
      const rec = await getRecord(bcvPath(args[0], 0, 0))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveBookNote': {
      await putRecord(bcvPath(args[0], 0, 0), String(args[1] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'GetChapterNotesVerses': {
      const b = Number(args[0])
      const c = Number(args[1])
      const prefix = `${b}_${c}_`
      const all = await getAllRecords()
      const out: string[] = []
      for (const r of all) {
        if (!r.path.endsWith('.md') || !r.content.trim()) continue
        const key = r.path.slice(0, -3)
        if (key.startsWith(prefix)) {
          out.push(key.slice(prefix.length))
        }
      }
      return { handled: true, result: out }
    }
    case 'HasBookNote': {
      const rec = await getRecord(bcvPath(args[0], 0, 0))
      return { handled: true, result: !!(rec && rec.content.trim()) }
    }
    case 'ListAllNotes': {
      const all = await getAllRecords()
      const keys = all
        .filter((r) => r.path.endsWith('.md') && r.content.trim() && BCV_KEY_RE.test(r.path.slice(0, -3)))
        .map((r) => r.path.slice(0, -3))
        .sort()
      return { handled: true, result: keys }
    }
    case 'GetNotepad': {
      const rec = await getRecord('notepad.md')
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveNotepad': {
      await putRecord('notepad.md', String(args[0] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'ListTopicNotes': {
      const all = await getAllRecords()
      const notepad = all.find((r) => r.path === 'notepad.md')
      const topics = all
        .filter((r) => r.path.startsWith('topics/') && r.path.endsWith('.md') && r.content.trim())
        .map((r) => {
          const slug = r.path.slice('topics/'.length, -3)
          return {
            name: slug,
            title: slug,
            rel_path: r.path,
            snippet: topicSnippet(r.content),
          }
        })
        .sort((a, b) => a.title.toLowerCase().localeCompare(b.title.toLowerCase()))
      return {
        handled: true,
        result: [
          {
            name: 'notepad',
            title: 'Notepad',
            rel_path: 'notepad.md',
            snippet: topicSnippet(notepad?.content || ''),
          },
          ...topics,
        ],
      }
    }
    case 'GetTopicNote':
    case 'ReadTopicNote': {
      const rec = await getRecord(normalizeTopicPath(String(args[0] || '')))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveTopicNote': {
      await putRecord(normalizeTopicPath(String(args[0] || '')), String(args[1] || ''))
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'CreateTopicNote': {
      const slug = normalizeTopicSlug(String(args[0] || 'untitled'))
      const p = normalizeTopicPath(slug)
      const existing = await getRecord(p)
      if (!existing) {
        await putRecord(p, `# ${slug}\n\n`)
      }
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: p }
    }
    case 'RenameTopicNote': {
      const oldP = normalizeTopicPath(String(args[0] || ''))
      const newP = normalizeTopicPath(String(args[1] || ''))
      const rec = await getRecord(oldP)
      if (rec) {
        await putRecord(newP, rec.content, Date.now())
        if (oldP !== newP) await deleteRecord(oldP)
      }
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: newP }
    }
    case 'DeleteTopicNote': {
      const p = normalizeTopicPath(String(args[0] || ''))
      if (p !== 'notepad.md') await deleteRecord(p)
      emitLocal('notes-updated', true)
      scheduleNoteSync(emitLocal)
      return { handled: true, result: null }
    }
    case 'SearchNotes': {
      const q = String(args[0] || '').trim().toLowerCase()
      const all = await getAllRecords()
      if (!q) return { handled: true, result: [] }
      const hits = all
        .filter((r) => r.content.toLowerCase().includes(q) || r.path.toLowerCase().includes(q))
        .map((r) => {
          let key = r.path
          if (r.path === 'notepad.md') {
            key = 'notepad'
          } else if (r.path.startsWith('topics/') && r.path.endsWith('.md')) {
            key = 'topic:' + r.path.slice('topics/'.length, -3)
          } else if (r.path.endsWith('.md') && BCV_KEY_RE.test(r.path.slice(0, -3))) {
            key = r.path.slice(0, -3)
          }
          return { key, snippet: topicSnippet(r.content) }
        })
      return { handled: true, result: hits }
    }
    case 'ExportNotesZip': {
      const all = await getAllRecords()
      const zipBytes = createNotesZip(
        all
          .filter((r) => r.path && r.content.trim())
          .map((r) => ({ path: canonicalPath(r.path), content: r.content })),
      )
      const blob = new Blob([zipBytes.slice()], { type: 'application/zip' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = 'accordbible_notes.zip'
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      setTimeout(() => URL.revokeObjectURL(url), 1000)
      return { handled: true, result: 'accordbible_notes.zip' }
    }
    case 'ImportNotesArchive': {
      return new Promise((resolve) => {
        const input = document.createElement('input')
        input.type = 'file'
        input.accept = '.zip,.json,.md'
        input.onchange = async () => {
          const file = input.files?.[0]
          if (!file) return resolve({ handled: true, result: 0 })
          const lower = file.name.toLowerCase()
          let count = 0

          const importSingleEntry = async (entryPath: string, body: string) => {
            const norm = entryPath.replace(/\\/g, '/').replace(/^\/+/, '')
            const base = norm.split('/').pop() || ''
            if (!base || base === 'bible_index.json' || norm.includes('..')) return false
            const bLower = base.toLowerCase()
            if (bLower.endsWith('.json')) {
              try {
                const obj = JSON.parse(body)
                if (obj && typeof obj === 'object' && typeof obj.content === 'string') {
                  if (typeof obj.topic === 'string' && obj.topic.trim()) {
                    await putRecord(normalizeTopicPath(obj.topic), obj.content)
                    return true
                  }
                  const vid = String(obj.verse_id || base.slice(0, -5)).trim()
                  if (BCV_KEY_RE.test(vid)) {
                    await putRecord(`${vid}.md`, obj.content)
                    return true
                  }
                }
              } catch {
                return false
              }
              return false
            }
            if (bLower.endsWith('.md')) {
              if (norm.toLowerCase().startsWith('conflicts/')) {
                return false
              }
              if (norm.toLowerCase().startsWith('topics/')) {
                await putRecord(normalizeTopicPath(norm), body)
                return true
              }
              const stem = base.slice(0, -3)
              const canon = canonicalPath(base)
              if (canon === 'notepad.md' || BCV_KEY_RE.test(canon.slice(0, -3))) {
                await putRecord(canon, body)
                return true
              }
              await putRecord(normalizeTopicPath(stem), body)
              return true
            }
            return false
          }

          if (lower.endsWith('.zip')) {
            try {
              const buf = new Uint8Array(await file.arrayBuffer())
              const entries = await readNotesZip(buf)
              for (const entry of entries) {
                if (await importSingleEntry(entry.path, entry.content)) count++
              }
            } catch {
              // ignore invalid zip
            }
          } else if (lower.endsWith('.json')) {
            const text = await file.text()
            try {
              const parsed = JSON.parse(text)
              if (Array.isArray(parsed)) {
                for (const item of parsed) {
                  if (item?.path && typeof item.content === 'string') {
                    await putRecord(canonicalPath(item.path), item.content, item.updated_at || Date.now())
                    count++
                  }
                }
              } else if (await importSingleEntry(file.name, text)) {
                count = 1
              }
            } catch {
              // ignore invalid JSON
            }
          } else {
            const text = await file.text()
            if (await importSingleEntry(file.name, text)) count = 1
          }

          if (count > 0) {
            emitLocal('notes-updated', true)
            scheduleNoteSync(emitLocal)
          }
          resolve({ handled: true, result: count })
        }
        input.click()
      })
    }
    case 'NotesSyncStatus':
    case 'GetGoogleDriveStatus': {
      lastEmitLocal = emitLocal
      const [st, conflicts] = await Promise.all([refreshDriveStatus(), countConflictCopies()])
      return {
        handled: true,
        result: buildSyncStatus(st.configured, st.connected, conflicts),
      }
    }
    case 'ConnectGoogleDrive': {
      return new Promise((resolve) => {
        const popup = window.open('/auth/google/login', 'accordbible_gdrive', 'width=520,height=640')
        if (!popup) {
          window.location.href = '/auth/google/login'
          resolve({ handled: true, result: buildSyncStatus(true, false) })
          return
        }
        let settled = false
        const finish = async (didConnect: boolean) => {
          if (settled) return
          settled = true
          window.removeEventListener('message', onMsg)
          window.clearInterval(closedTimer)
          if (didConnect) {
            updateDriveConnected(true)
            await syncWithGoogleDrive(emitLocal, { silent: false })
          }
          const st = await handleLocalNotesRPC('NotesSyncStatus', [], emitLocal)
          resolve(st)
        }
        const onMsg = (ev: MessageEvent) => {
          if (ev.data?.type === 'accordbible-gdrive-connected') {
            void finish(true)
          }
        }
        window.addEventListener('message', onMsg)
        const closedTimer = window.setInterval(() => {
          if (popup.closed) {
            void finish(false)
          }
        }, 500)
      })
    }
    case 'DisconnectGoogleDrive': {
      stopAutoSyncLoop()
      driveConnected = false
      await fetch('/auth/google/logout', { method: 'POST', credentials: 'include' })
      return handleLocalNotesRPC('NotesSyncStatus', [], emitLocal)
    }
    case 'SyncNotesNow': {
      const rep = await syncWithGoogleDrive(emitLocal, { silent: false })
      return { handled: true, result: rep }
    }
    default:
      return { handled: false }
  }
}

async function syncWithGoogleDrive(
  emitLocal: (event: string, payload: any) => void,
  options: { silent?: boolean } = {},
) {
  lastEmitLocal = emitLocal
  if (syncInFlight) {
    syncPending = true
    return { uploaded: 0, downloaded: 0, removed: 0, conflicts: 0, error: '' }
  }
  syncInFlight = true
  try {
    await migrateLegacyRecordsIfNeeded()
    const local = await getAllRecords()
    const baseline = loadSyncBaseline()
    const res = await fetch('/api/notes/drive/sync', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ notes: local, state: baseline.state }),
    })
    if (res.status === 401) {
      updateDriveConnected(false)
      const errRep = { uploaded: 0, downloaded: 0, removed: 0, conflicts: 0, error: 'not signed in to Google Drive' }
      if (!options.silent) emitLocal('notes-sync', errRep)
      return errRep
    }
    const data = await res.json().catch(() => ({ error: 'Sync failed' }))
    let localMutated = false
    if (Array.isArray(data.updated)) {
      for (const item of data.updated) {
        if (item?.path && typeof item.content === 'string') {
          await putRecord(canonicalPath(item.path), item.content, item.updated_at || Date.now())
          localMutated = true
        }
      }
    }
    if (Array.isArray(data.deleted)) {
      for (const delPath of data.deleted) {
        if (typeof delPath === 'string' && delPath) {
          await deleteRecord(canonicalPath(delPath))
          localMutated = true
        }
      }
    }
    if (Array.isArray(data.conflict_copies)) {
      for (const item of data.conflict_copies) {
        if (item?.path && typeof item.content === 'string' && item.content.trim()) {
          await putRecord(item.path, item.content, item.updated_at || Date.now())
          localMutated = true
        }
      }
    }
    if (localMutated) {
      emitLocal('notes-updated', true)
    }
    if (data.state && typeof data.state === 'object' && !data.error) {
      saveSyncBaseline({
        state: data.state,
        last_sync: typeof data.last_sync === 'string' ? data.last_sync : new Date().toISOString(),
      })
    }
    const report = {
      uploaded: data.uploaded || 0,
      downloaded: data.downloaded || 0,
      removed: data.removed || 0,
      conflicts: data.conflicts || 0,
      error: data.error || '',
    }
    if (!options.silent || !report.error || report.uploaded > 0 || report.downloaded > 0 || report.removed > 0) {
      emitLocal('notes-sync', report)
    }
    return report
  } finally {
    syncInFlight = false
    if (syncPending) {
      syncPending = false
      if (driveConnected && lastEmitLocal) {
        void syncWithGoogleDrive(lastEmitLocal, { silent: true })
      }
    }
  }
}
