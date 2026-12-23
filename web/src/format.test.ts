import { expect, test } from 'vitest'
import { ago, bytes, count, duration, millis } from './format.ts'

test('sizes', () => {
  expect(bytes(0)).toBe('0 B')
  expect(bytes(1536)).toBe('1.5 KB')
  expect(bytes(500 * 1024 ** 3)).toBe('500 GB')
})

test('counts', () => {
  expect(count(9999)).toBe('9,999')
  expect(count(4_000_800)).toBe('4M')
})

test('durations', () => {
  expect(millis(0.2)).toBe('<1 ms')
  expect(millis(1500)).toBe('1.5 s')
  expect(duration(119.9)).toBe('1 min 59 s')
  expect(duration(1699)).toBe('28 min')
  expect(duration(3700)).toBe('1 h 1 min')
  expect(duration(90_000)).toBe('1 day')
})

test('relative times', () => {
  const now = Date.parse('2026-06-01T12:00:00Z')
  expect(ago('2026-06-01T11:58:00Z', now)).toBe('2 minutes ago')
  expect(ago('2026-06-08T12:00:00Z', now)).toBe('in 7 days')
  expect(ago('1970-01-01T00:00:00Z', now)).toBe('never')
  expect(ago(null, now)).toBe('never')
})
