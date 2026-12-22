// Browser-local IndexedDB notes store + per-user Google Drive sync (zero server storage)

export interface LocalNoteRecord {
  path: string
  content: string
  updated_at: number
}

const DB_NAME = 'accordbible_notes_v1'
const STORE_NAME = 'notes'

let dbPromise: Promise<IDBDatabase> | null = null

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
    if (content === '') {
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

function versePath(b: number, c: number, v: number) {
  return `v_${b}_${c}_${v}.md`
}
function chapterPath(b: number, c: number) {
  return `c_${b}_${c}.md`
}
function bookPath(b: number) {
  return `b_${b}.md`
}
function normalizeTopicPath(rel: string) {
  let clean = (rel || '').trim().replace(/^\/+/, '')
  if (!clean || clean === 'notepad.md') return 'notepad.md'
  if (!clean.startsWith('topics/')) clean = `topics/${clean}`
  if (!clean.endsWith('.md')) clean += '.md'
  return clean
}

export async function handleLocalNotesRPC(
  method: string,
  args: any[],
  emitLocal: (event: string, payload: any) => void,
): Promise<{ handled: boolean; result?: any }> {
  switch (method) {
    case 'GetVerseNote': {
      const rec = await getRecord(versePath(args[0], args[1], args[2]))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveVerseNote': {
      await putRecord(versePath(args[0], args[1], args[2]), String(args[3] || ''))
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'GetChapterNote': {
      const rec = await getRecord(chapterPath(args[0], args[1]))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveChapterNote': {
      await putRecord(chapterPath(args[0], args[1]), String(args[2] || ''))
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'GetBookNote': {
      const rec = await getRecord(bookPath(args[0]))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveBookNote': {
      await putRecord(bookPath(args[0]), String(args[1] || ''))
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'GetChapterNotesVerses': {
      const b = Number(args[0])
      const c = Number(args[1])
      const prefix = `v_${b}_${c}_`
      const all = await getAllRecords()
      const out: string[] = []
      for (const r of all) {
        if (r.path === chapterPath(b, c) && r.content.trim()) {
          out.push('0')
        } else if (r.path.startsWith(prefix) && r.path.endsWith('.md') && r.content.trim()) {
          out.push(r.path.slice(prefix.length, -3))
        }
      }
      return { handled: true, result: out }
    }
    case 'HasBookNote': {
      const rec = await getRecord(bookPath(args[0]))
      return { handled: true, result: !!(rec && rec.content.trim()) }
    }
    case 'GetNotepad': {
      const rec = await getRecord('notepad.md')
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveNotepad': {
      await putRecord('notepad.md', String(args[0] || ''))
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'ListTopicNotes': {
      const all = await getAllRecords()
      const topics = all
        .filter((r) => r.path.startsWith('topics/') && r.path.endsWith('.md'))
        .map((r) => ({
          path: r.path,
          name: r.path.slice('topics/'.length, -3),
          is_notepad: false,
        }))
        .sort((a, b) => a.name.localeCompare(b.name))
      return {
        handled: true,
        result: [{ path: 'notepad.md', name: 'Notepad', is_notepad: true }, ...topics],
      }
    }
    case 'ReadTopicNote': {
      const rec = await getRecord(normalizeTopicPath(String(args[0] || '')))
      return { handled: true, result: rec?.content || '' }
    }
    case 'SaveTopicNote': {
      await putRecord(normalizeTopicPath(String(args[0] || '')), String(args[1] || ''))
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'CreateTopicNote': {
      const p = normalizeTopicPath(String(args[0] || 'untitled'))
      const existing = await getRecord(p)
      if (!existing) {
        await putRecord(p, `# ${String(args[0] || 'Untitled')}\n\n`)
      }
      emitLocal('notes-updated', true)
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
      return { handled: true, result: newP }
    }
    case 'DeleteTopicNote': {
      const p = normalizeTopicPath(String(args[0] || ''))
      if (p !== 'notepad.md') await deleteRecord(p)
      emitLocal('notes-updated', true)
      return { handled: true, result: null }
    }
    case 'SearchNotes': {
      const q = String(args[0] || '').trim().toLowerCase()
      const all = await getAllRecords()
      if (!q) return { handled: true, result: [] }
      const hits = all
        .filter((r) => r.content.toLowerCase().includes(q) || r.path.toLowerCase().includes(q))
        .map((r) => ({ path: r.path, title: r.path, snippet: r.content.slice(0, 200) }))
      return { handled: true, result: hits }
    }
    case 'ExportNotesZip': {
      const all = await getAllRecords()
      const blob = new Blob([JSON.stringify(all, null, 2)], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = 'accordbible_notes.json'
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      setTimeout(() => URL.revokeObjectURL(url), 1000)
      return { handled: true, result: 'accordbible_notes.json' }
    }
    case 'ImportNotesArchive': {
      return new Promise((resolve) => {
        const input = document.createElement('input')
        input.type = 'file'
        input.accept = '.json,.md'
        input.onchange = async () => {
          const file = input.files?.[0]
          if (!file) return resolve({ handled: true, result: 0 })
          const text = await file.text()
          let count = 0
          if (file.name.endsWith('.json')) {
            try {
              const arr = JSON.parse(text)
              if (Array.isArray(arr)) {
                for (const item of arr) {
                  if (item?.path && typeof item.content === 'string') {
                    await putRecord(item.path, item.content, item.updated_at || Date.now())
                    count++
                  }
                }
              }
            } catch {
              // ignore invalid JSON
            }
          } else {
            await putRecord(normalizeTopicPath(file.name), text)
            count = 1
          }
          if (count > 0) emitLocal('notes-updated', true)
          resolve({ handled: true, result: count })
        }
        input.click()
      })
    }
    case 'GetGoogleDriveStatus': {
      const res = await fetch('/auth/google/status', { credentials: 'include' })
      const data = await res.json().catch(() => ({}))
      return {
        handled: true,
        result: {
          configured: !!data.configured,
          connected: !!data.connected,
          message: data.configured ? '' : 'Google Drive sync is not configured on this server.',
        },
      }
    }
    case 'ConnectGoogleDrive': {
      return new Promise((resolve) => {
        const popup = window.open('/auth/google/login', 'accordbible_gdrive', 'width=520,height=640')
        if (!popup) {
          window.location.href = '/auth/google/login'
          resolve({ handled: true, result: { configured: true, connected: false } })
          return
        }
        let settled = false
        const finish = async (didConnect: boolean) => {
          if (settled) return
          settled = true
          window.removeEventListener('message', onMsg)
          window.clearInterval(closedTimer)
          if (didConnect) {
            await syncWithGoogleDrive(emitLocal)
          }
          const st = await handleLocalNotesRPC('GetGoogleDriveStatus', [], emitLocal)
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
      await fetch('/auth/google/logout', { method: 'POST', credentials: 'include' })
      return handleLocalNotesRPC('GetGoogleDriveStatus', [], emitLocal)
    }
    case 'SyncNotesNow': {
      const rep = await syncWithGoogleDrive(emitLocal)
      return { handled: true, result: rep }
    }
    default:
      return { handled: false }
  }
}

async function syncWithGoogleDrive(emitLocal: (event: string, payload: any) => void) {
  const local = await getAllRecords()
  const res = await fetch('/api/notes/drive/sync', {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ notes: local }),
  })
  const data = await res.json().catch(() => ({ error: 'Sync failed' }))
  if (Array.isArray(data.updated)) {
    for (const item of data.updated) {
      if (item?.path && typeof item.content === 'string') {
        await putRecord(item.path, item.content, item.updated_at || Date.now())
      }
    }
    if (data.updated.length > 0) {
      emitLocal('notes-updated', true)
    }
  }
  const report = {
    uploaded: data.uploaded || 0,
    downloaded: data.downloaded || 0,
    removed: 0,
    conflicts: 0,
    error: data.error || '',
  }
  emitLocal('notes-sync', report)
  return report
}
