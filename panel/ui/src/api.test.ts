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
})

test('throws on http errors', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('nope', { status: 403 })))
  await expect(post('load', 'bad', {})).rejects.toThrow('http 403')
})
