export type Exit = { protocol: string; host: string; port: number | string; username: string; password: string }

export const blank = (): Exit => ({ protocol: 'socks5', host: '', port: '', username: '', password: '' })

export const validHost = (host: string) => !!host && /^[a-z0-9.:-]+$/i.test(host)

export const validPort = (port: number | string) => {
  const value = Number(port)
  return port !== '' && Number.isInteger(value) && value >= 1 && value <= 65535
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

// Parses 地址:端口[:账号:密码]; IPv6 literals use brackets, and the password
// may itself contain colons.
export function parseExitLine(line: string): Partial<Exit> | null {
  const match = line.trim().match(/^(\[[^\]]+\]|[^:]+):(\d+)(?::([^:]+):(.+))?$/)
  if (!match) return null
  return {
    host: match[1].replace(/^\[|\]$/g, ''),
    port: match[2],
    username: match[3] || '',
    password: match[4] || '',
  }
}
