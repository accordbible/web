const stops = new Map<string, () => void>()
let activeOwner = ''
let playGuardInstalled = false

function installPlayGuard() {
  if (playGuardInstalled || typeof document === 'undefined') return
  playGuardInstalled = true
  document.addEventListener('play', (ev) => {
    const started = ev.target
    if (!(started instanceof HTMLAudioElement)) return
    document.querySelectorAll('audio').forEach((other) => {
      if (other !== started && !other.paused) {
        try {
          other.pause()
        } catch {}
      }
    })
  }, true)
}

export function bindAudioPlayer(id: string, stop: () => void) {
  installPlayGuard()
  stops.set(id, stop)
}

export function unbindAudioPlayer(id: string) {
  stops.delete(id)
  if (activeOwner === id) activeOwner = ''
}

export function isAudioOwner(id: string): boolean {
  return activeOwner === id
}

export function claimAudioPlayer(ownerId: string) {
  activeOwner = ownerId
  for (const [id, stop] of stops.entries()) {
    if (id !== ownerId) {
      try {
        stop()
      } catch {}
    }
  }
}

export async function resolveAudioSrc(rawUrl: string): Promise<string> {
  return rawUrl
}
