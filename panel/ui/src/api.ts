import type { Exit } from './exit'

export type Reply = {
  mac?: boolean
  error?: string
  ip?: string
  restarted?: boolean
  entries?: Exit[]
  hasPassword?: boolean
  settings?: Partial<Exit> & { on?: boolean }
  window?: boolean
}

export async function post(action: string, token: string, data: Record<string, unknown>): Promise<Reply> {
  const res = await fetch('/' + action, {
    method: 'POST',
    headers: { 'X-Panel': token, 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  if (!res.ok) throw new Error('http ' + res.status)
  return res.json()
}
