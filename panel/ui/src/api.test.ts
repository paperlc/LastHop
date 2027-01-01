import { afterEach, expect, test, vi } from 'vitest'
import { post } from './api'

afterEach(() => vi.unstubAllGlobals())

test('posts JSON with the panel token', async () => {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(JSON.stringify({ ip: '203.0.113.7' }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }),
  )
  vi.stubGlobal('fetch', fetchMock)
  const reply = await post('check', 'secret', { on: true })
  expect(reply.ip).toBe('203.0.113.7')
  const [url, init] = fetchMock.mock.calls[0]
  expect(url).toBe('/check')
  expect(init.method).toBe('POST')
  expect(init.headers['X-Panel']).toBe('secret')
  expect(JSON.parse(init.body)).toEqual({ on: true })
  expect(init.signal).toBeInstanceOf(AbortSignal)
})

test('falls back to AbortController when AbortSignal.timeout is unavailable', async () => {
  vi.useFakeTimers()
  const timeout = AbortSignal.timeout
  try {
    Object.defineProperty(AbortSignal, 'timeout', { value: undefined, configurable: true })
    let captured: AbortSignal | undefined
    vi.stubGlobal(
      'fetch',
      vi.fn().mockImplementation((_url: string, init: { signal: AbortSignal }) => {
        captured = init.signal
        return new Promise(() => {})
      }),
    )
    void post('load', 't', {})
    expect(captured?.aborted).toBe(false)
    vi.advanceTimersByTime(10001)
    expect(captured?.aborted).toBe(true)
  } finally {
    Object.defineProperty(AbortSignal, 'timeout', { value: timeout, configurable: true })
    vi.useRealTimers()
  }
})

test('propagates timeout errors from fetch', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new DOMException('The operation timed out.', 'TimeoutError')))
  await expect(post('check', 't', {})).rejects.toThrow('timed out')
})

test('throws on http errors', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('nope', { status: 403 })))
  await expect(post('load', 'bad', {})).rejects.toThrow('http 403')
})
