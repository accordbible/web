// Zero-dependency client-side ZIP helper for AccordBible Web notes export/import.
// Produces standard UTF-8 ZIP archives readable by Go archive/zip (Desktop/Mobile),
// macOS Archive Utility, Windows Explorer, and unzip. Reads both STORE (0) and
// DEFLATE (8, via browser DecompressionStream('deflate-raw')) entries.

export interface ZipTextEntry {
  path: string
  content: string
}

const CRC_TABLE = (() => {
  const table = new Uint32Array(256)
  for (let i = 0; i < 256; i++) {
    let c = i
    for (let j = 0; j < 8; j++) {
      c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1)
    }
    table[i] = c >>> 0
  }
  return table
})()

function crc32(data: Uint8Array): number {
  let c = 0xffffffff
  for (let i = 0; i < data.length; i++) {
    c = CRC_TABLE[(c ^ data[i]) & 0xff] ^ (c >>> 8)
  }
  return (c ^ 0xffffffff) >>> 0
}

function dosDateTime(date: Date): { time: number; date: number } {
  const y = Math.max(1980, date.getFullYear()) - 1980
  const m = date.getMonth() + 1
  const d = date.getDate()
  const hh = date.getHours()
  const mm = date.getMinutes()
  const ss = Math.floor(date.getSeconds() / 2)
  return {
    time: (hh << 11) | (mm << 5) | ss,
    date: (y << 9) | (m << 5) | d,
  }
}

export function createNotesZip(entries: ZipTextEntry[]): Uint8Array {
  const enc = new TextEncoder()
  const now = dosDateTime(new Date())
  const localParts: Uint8Array[] = []
  const centralParts: Uint8Array[] = []
  let offset = 0

  for (const entry of entries) {
    const cleanPath = entry.path.replace(/^\/+/, '').replace(/\\/g, '/')
    if (!cleanPath) continue
    const nameBytes = enc.encode(cleanPath)
    const bodyBytes = enc.encode(entry.content)
    const crc = crc32(bodyBytes)

    // Local file header (30 bytes + name)
    const localHeader = new Uint8Array(30 + nameBytes.length)
    const ldv = new DataView(localHeader.buffer)
    ldv.setUint32(0, 0x04034b50, true) // signature
    ldv.setUint16(4, 20, true)         // version needed
    ldv.setUint16(6, 0x0800, true)     // UTF-8 filename flag
    ldv.setUint16(8, 0, true)          // compression: STORE (0)
    ldv.setUint16(10, now.time, true)
    ldv.setUint16(12, now.date, true)
    ldv.setUint32(14, crc, true)
    ldv.setUint32(18, bodyBytes.length, true)
    ldv.setUint32(22, bodyBytes.length, true)
    ldv.setUint16(26, nameBytes.length, true)
    ldv.setUint16(28, 0, true)         // extra length
    localHeader.set(nameBytes, 30)

    localParts.push(localHeader, bodyBytes)

    // Central directory header (46 bytes + name)
    const central = new Uint8Array(46 + nameBytes.length)
    const cdv = new DataView(central.buffer)
    cdv.setUint32(0, 0x02014b50, true) // signature
    cdv.setUint16(4, 20, true)         // version made by
    cdv.setUint16(6, 20, true)         // version needed
    cdv.setUint16(8, 0x0800, true)     // UTF-8 flag
    cdv.setUint16(10, 0, true)         // compression: STORE
    cdv.setUint16(12, now.time, true)
    cdv.setUint16(14, now.date, true)
    cdv.setUint32(16, crc, true)
    cdv.setUint32(20, bodyBytes.length, true)
    cdv.setUint32(24, bodyBytes.length, true)
    cdv.setUint16(28, nameBytes.length, true)
    cdv.setUint16(30, 0, true)         // extra len
    cdv.setUint16(32, 0, true)         // comment len
    cdv.setUint16(34, 0, true)         // disk start
    cdv.setUint16(36, 0, true)         // internal attrs
    cdv.setUint32(38, 0, true)         // external attrs
    cdv.setUint32(42, offset, true)    // local header offset
    central.set(nameBytes, 46)
    centralParts.push(central)

    offset += localHeader.length + bodyBytes.length
  }

  let centralSize = 0
  for (const p of centralParts) centralSize += p.length

  // End of central directory (22 bytes)
  const eocd = new Uint8Array(22)
  const edv = new DataView(eocd.buffer)
  edv.setUint32(0, 0x06054b50, true)
  edv.setUint16(4, 0, true)
  edv.setUint16(6, 0, true)
  edv.setUint16(8, centralParts.length, true)
  edv.setUint16(10, centralParts.length, true)
  edv.setUint32(12, centralSize, true)
  edv.setUint32(16, offset, true)
  edv.setUint16(20, 0, true)

  const totalSize = offset + centralSize + eocd.length
  const out = new Uint8Array(totalSize)
  let pos = 0
  for (const p of localParts) {
    out.set(p, pos)
    pos += p.length
  }
  for (const p of centralParts) {
    out.set(p, pos)
    pos += p.length
  }
  out.set(eocd, pos)
  return out
}

async function inflateRaw(data: Uint8Array): Promise<Uint8Array> {
  if (typeof DecompressionStream === 'undefined') {
    throw new Error('This browser does not support compressed ZIP import.')
  }
  const ds = new DecompressionStream('deflate-raw')
  const stream = new Blob([data.slice()]).stream().pipeThrough(ds)
  const buf = await new Response(stream).arrayBuffer()
  return new Uint8Array(buf)
}

export async function readNotesZip(bytes: Uint8Array): Promise<ZipTextEntry[]> {
  const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  const dec = new TextDecoder()

  // Locate End of Central Directory (scan backward from end).
  let eocdOffset = -1
  const minOffset = Math.max(0, bytes.length - 65557)
  for (let i = bytes.length - 22; i >= minOffset; i--) {
    if (dv.getUint32(i, true) === 0x06054b50) {
      eocdOffset = i
      break
    }
  }
  if (eocdOffset < 0) {
    throw new Error('Invalid ZIP archive')
  }

  const totalEntries = dv.getUint16(eocdOffset + 10, true)
  const cdOffset = dv.getUint32(eocdOffset + 16, true)
  const out: ZipTextEntry[] = []

  let ptr = cdOffset
  for (let i = 0; i < totalEntries && ptr + 46 <= bytes.length; i++) {
    if (dv.getUint32(ptr, true) !== 0x02014b50) break
    const method = dv.getUint16(ptr + 10, true)
    const compSize = dv.getUint32(ptr + 20, true)
    const nameLen = dv.getUint16(ptr + 28, true)
    const extraLen = dv.getUint16(ptr + 30, true)
    const commentLen = dv.getUint16(ptr + 32, true)
    const localOffset = dv.getUint32(ptr + 42, true)

    const name = dec.decode(bytes.subarray(ptr + 46, ptr + 46 + nameLen))
    ptr += 46 + nameLen + extraLen + commentLen

    if (!name || name.endsWith('/') || name.includes('..')) continue
    if (localOffset + 30 > bytes.length || dv.getUint32(localOffset, true) !== 0x04034b50) continue

    const localNameLen = dv.getUint16(localOffset + 26, true)
    const localExtraLen = dv.getUint16(localOffset + 28, true)
    const dataStart = localOffset + 30 + localNameLen + localExtraLen
    const compData = bytes.subarray(dataStart, dataStart + compSize)

    let rawData: Uint8Array
    if (method === 0) {
      rawData = compData
    } else if (method === 8) {
      rawData = await inflateRaw(compData)
    } else {
      continue
    }
    out.push({ path: name.replace(/\\/g, '/'), content: dec.decode(rawData) })
  }
  return out
}
