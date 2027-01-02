export type Exit = { name: string; protocol: string; host: string; port: number | string; username: string; password: string }

export const blank = (): Exit => ({ name: '', protocol: 'socks5', host: '', port: '', username: '', password: '' })

export const validHost = (host: string) => !!host && /^[a-z0-9.:-]+$/i.test(host)

export const validPort = (port: number | string) => {
  const value = Number(port)
  return port !== '' && Number.isInteger(value) && value >= 1 && value <= 65535
}

export type DirtyState = { form: Exit; original: Exit | null; current: number; on: boolean; savedOn: boolean }

// A form is dirty when chaining differs from what was saved, when a non-active
// exit row is selected, or when any field differs from the last loaded values.
export function exitDirty(s: DirtyState): boolean {
  if (s.on !== s.savedOn) return true
  if (s.current > 0) return true
  const o = s.original
  if (!o) {
    return !!(s.form.name || s.form.host || s.form.port || s.form.username || s.form.password) || s.form.protocol !== 'socks5'
  }
  return (
    s.form.name !== o.name ||
    s.form.protocol !== o.protocol ||
    s.form.host !== o.host ||
    String(s.form.port) !== String(o.port) ||
    s.form.username !== o.username ||
    s.form.password !== o.password
  )
}

// The server keeps a saved password only when nothing but the password field
// changed, so the same rule is checked before the request is sent.
export function passwordKept(saved: Exit | null, hasPassword: boolean, form: Exit): boolean {
  return (
    hasPassword &&
    !!saved &&
    saved.host === form.host &&
    saved.protocol === form.protocol &&
    saved.username === form.username &&
    Number(saved.port) === Number(form.port)
  )
}

function decode(value: string): string | null {
  try {
    return decodeURIComponent(value)
  } catch {
    return null
  }
}

// Accepts 地址:端口[:账号:密码], standard SOCKS/HTTP URIs and 账号:密码@地址:端口.
export function parseExitLine(line: string): Partial<Exit> | null {
  const raw = line.trim()
  const scheme = raw.match(/^(socks5|https?):\/\//i)
  if (!scheme) {
    const match = raw.match(/^(\[[^\]]+\]|[^:]+):(\d+)(?::([^:]+):(.+))?$/)
    if (match) {
      return {
        host: match[1].replace(/^\[|\]$/g, ''),
        port: match[2],
        username: match[3] || '',
        password: match[4] || '',
      }
    }
    if (!raw.includes('@')) return null
  }

  const hash = raw.indexOf('#')
  const target = hash >= 0 ? raw.slice(0, hash) : raw
  const name = hash >= 0 ? decode(raw.slice(hash + 1).trim()) : ''
  if (name === null) return null
  const protocol = scheme ? scheme[1].toLowerCase() : 'socks5'
  let url: URL
  try {
    url = new URL(scheme ? target : `socks5://${target}`)
  } catch {
    return null
  }
  const username = decode(url.username)
  const password = decode(url.password)
  if (username === null || password === null || !!username !== !!password) return null
  if (url.search || (url.pathname && url.pathname !== '/')) return null
  const host = url.hostname.replace(/^\[|\]$/g, '')
  const port = url.port || (protocol === 'http' ? '80' : protocol === 'https' ? '443' : '')
  if (!validHost(host) || !validPort(port)) return null
  return { name, protocol, host, port, username, password }
}
