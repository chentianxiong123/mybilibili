import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  createTracker,
  getSessionId,
  sanitizeProps,
  type FetchResponse
} from './tracker'

let t: ReturnType<typeof createTracker>

function makeBeacon() {
  const bodies: Blob[] = []
  const fn = vi.fn((_url: string, body: Blob) => {
    bodies.push(body)
    return true
  })
  return { fn, bodies }
}

describe('tracker.ts', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.useRealTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('定量 flush：满 10 条立即用 sendBeacon 一次发出', async () => {
    const beacon = makeBeacon()
    const t = createTracker({ sendBeacon: beacon.fn, fetchImpl: vi.fn() })
    for (let i = 0; i < 10; i++) t.trackClick('like', { manuscript_id: i })
    expect(t.pending).toHaveLength(0)
    await vi.waitFor(() => expect(beacon.fn).toHaveBeenCalledTimes(1))
    const payload = JSON.parse(await beacon.bodies[0]!.text())
    expect(payload.events).toHaveLength(10)
    expect(payload.events[0]).toMatchObject({
      event: 'click',
      target: 'like',
      props: { manuscript_id: 0 },
      session_id: expect.any(String),
      occurred_at: expect.any(String)
    })
    t.destroy()
  })

  it('定时 flush：未满 10 条也在间隔到达后发出', async () => {
    const beacon = makeBeacon()
    t = createTracker({ sendBeacon: beacon.fn, flushIntervalMs: 50, maxBatch: 100 })
    t.trackPageView('/video/1', 'https://example.com/search?keyword=secret#top')
    expect(t.pending).toHaveLength(1)
    await new Promise(resolve => setTimeout(resolve, 80))
    expect(beacon.fn).toHaveBeenCalledTimes(1)
    const payload = JSON.parse(await beacon.bodies[0]!.text())
    expect(payload.events[0]).toMatchObject({ event: 'page_view', page: '/video/1' })
    expect(payload.events[0].props).toEqual({ referrer: 'https://example.com/search' })
    t.destroy()
  })

  it('sendBeacon 不可用时用 fetch keepalive 回退', async () => {
    const fetchImpl = vi.fn().mockResolvedValue({ ok: true, status: 200 } as FetchResponse)
    const t = createTracker({ sendBeacon: () => false, fetchImpl, warn: vi.fn() })
    t.trackImpression('home_video_card', { manuscript_id: 7 })
    await t.flush()
    expect(fetchImpl).toHaveBeenCalledTimes(1)
    const [url, body] = fetchImpl.mock.calls[0] as [string, string]
    expect(url).toBe('/__api_proxy/track')
    expect(JSON.parse(body).events[0]).toMatchObject({ event: 'impression', target: 'home_video_card' })
    // 真实实现在 fetch 调用里带 keepalive: true / credentials: 'same-origin'。
    t.destroy()
  })

  it('fetch 失败重试 1 次后丢弃并 warn，不抛错', async () => {
    const warn = vi.fn()
    const fetchImpl = vi.fn().mockRejectedValue(new Error('offline'))
    const t = createTracker({ sendBeacon: () => false, fetchImpl, warn })
    t.trackClick('like')
    await expect(t.flush()).resolves.toBeUndefined()
    expect(fetchImpl).toHaveBeenCalledTimes(2)
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('dropped 1 event(s)'))
    expect(t.pending).toHaveLength(0)
    t.destroy()
  })

  it('session_id 从 localStorage 持久化并复用', () => {
    const first = getSessionId()
    expect(first).toBeTruthy()
    expect(localStorage.getItem('mb_tracking_session_id')).toBe(first)
    expect(getSessionId()).toBe(first)
  })

  it('props 过滤敏感键、非标量与超长值', () => {
    const clean = sanitizeProps({
      manuscript_id: 12,
      liked: true,
      password: 'hunter2',
      access_token: 'abc',
      user_input: 'secret text',
      nested: { a: 1 },
      long: 'x'.repeat(200)
    })!
    expect(clean).toEqual({ manuscript_id: 12, liked: true, long: 'x'.repeat(128) })
    expect(clean.password).toBeUndefined()
    expect(clean.nested).toBeUndefined()
    expect(sanitizeProps(undefined)).toBeUndefined()
  })

  it('destroy 后停止采集', async () => {
    const beacon = makeBeacon()
    const t = createTracker({ sendBeacon: beacon.fn })
    t.destroy()
    t.trackClick('like')
    await t.flush()
    expect(beacon.fn).not.toHaveBeenCalled()
  })
})

