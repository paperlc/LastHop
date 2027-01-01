import { describe, expect, test } from 'vitest'
import { blank, parseExitLine, passwordKept, validHost, validPort, type Exit } from './exit'

describe('parseExitLine', () => {
  test('accepts host and port only', () => {
    expect(parseExitLine('example.com:1080')).toEqual({ host: 'example.com', port: '1080', username: '', password: '' })
  })
  test('trims whitespace and reads credentials', () => {
    expect(parseExitLine('  198.51.100.7:8080:user:pass  ')).toEqual({
      host: '198.51.100.7',
      port: '8080',
      username: 'user',
      password: 'pass',
    })
  })
  test('unwraps bracketed IPv6 literals', () => {
    expect(parseExitLine('[2001:db8::1]:1080')).toEqual({ host: '2001:db8::1', port: '1080', username: '', password: '' })
  })
  test('keeps colons inside the password', () => {
    expect(parseExitLine('[2001:db8::1]:1080:u:p:a:ss')?.password).toBe('p:a:ss')
  })
  test('rejects malformed lines', () => {
    for (const line of ['', 'example.com', 'example.com:abc', 'example.com:1080:user', 'host:1080::pass']) {
      expect(parseExitLine(line), line).toBeNull()
    }
  })
})

describe('passwordKept', () => {
  const saved: Exit = { protocol: 'socks5', host: 'example.com', port: 1080, username: 'user', password: '' }
  test('accepts a numeric-string port round trip', () => {
    expect(passwordKept(saved, true, { ...saved, port: '1080' })).toBe(true)
  })
  test('requires a stored password and a loaded entry', () => {
    expect(passwordKept(saved, false, saved)).toBe(false)
    expect(passwordKept(null, true, saved)).toBe(false)
  })
  test('rejects any other field change', () => {
    for (const form of [
      { ...saved, host: 'other.example' },
      { ...saved, protocol: 'http' },
      { ...saved, username: 'other' },
      { ...saved, port: 1081 },
    ]) {
      expect(passwordKept(saved, true, form)).toBe(false)
    }
  })
})

describe('field validation', () => {
  test('port bounds and integer rule', () => {
    for (const port of [1, '1', 1080, '1080', 65535]) expect(validPort(port), String(port)).toBe(true)
    for (const port of ['', 0, -1, 1.5, 65536, 'abc']) expect(validPort(port), String(port)).toBe(false)
  })
  test('host alphabet', () => {
    for (const host of ['example.com', '198.51.100.7', '2001:db8::1', 'a-b']) expect(validHost(host)).toBe(true)
    for (const host of ['', 'exa mple.com', 'host_name']) expect(validHost(host)).toBe(false)
  })
  test('blank entries start as socks5 without credentials', () => {
    expect(blank()).toEqual({ protocol: 'socks5', host: '', port: '', username: '', password: '' })
  })
})
