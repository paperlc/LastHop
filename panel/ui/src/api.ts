import type { Exit } from './exit'

export type Reply = {
  script?: string
  mac?: boolean
  error?: string
  ip?: string
  restarted?: boolean
  entries?: Exit[]
  hasPassword?: boolean
  settings?: Partial<Exit> & { on?: boolean; scope?: string; groups?: string[] }
  window?: boolean
}

// /check can spend up to ~18 s across two egress probes plus restart latency,
// so give it a wider budget than local file operations. Avoid relying solely on
// AbortSignal.timeout for older WKWebView builds on macOS 11.
function timeoutSignal(ms: number): AbortSignal {
  const timeout = (AbortSignal as unknown as { timeout?: (ms: number) => AbortSignal }).timeout
  if (typeof timeout === 'function') return timeout.call(AbortSignal, ms)
  const controller = new AbortController()
  setTimeout(() => controller.abort(), ms)
  return controller.signal
}

export async function post(action: string, token: string, data: Record<string, unknown>): Promise<Reply> {
  const res = await fetch('/' + action, {
    method: 'POST',
    headers: { 'X-Panel': token, 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
    signal: timeoutSignal(action === 'check' ? 25000 : 10000),
  })
  if (!res.ok) throw new Error('http ' + res.status)
  return res.json()
}
