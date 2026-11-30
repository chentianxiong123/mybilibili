import { describe, it, expect, vi } from 'vitest'
import { attachPageViewTracking, reportInitialPageView, type PVRouter } from '~/utils/trackingHooks'

const trackPageView = vi.hoisted(() => vi.fn())
vi.mock('~/utils/tracker', () => ({ trackPageView }))

describe('PV 插件', () => {
  it('afterEach 上报 page_view，来源优先取上一个路由', () => {
    const handlers: Array<(to: { fullPath: string }, from: { fullPath: string }) => void> = []
    const router: PVRouter = { afterEach: (h) => { handlers.push(h) } }
    const report = vi.fn()
    const off = attachPageViewTracking(router, report, () => 'https://ref.example')
    handlers[0]!({ fullPath: '/video/1?t=2' }, { fullPath: '/' })
    expect(report).toHaveBeenCalledWith('/video/1?t=2', '/')
    off()
  })

  it('首次进入回退到 document.referrer', () => {
    const handlers: Array<(to: { fullPath: string }, from: { fullPath: string }) => void> = []
    const report = vi.fn()
    attachPageViewTracking({ afterEach: (h) => { handlers.push(h) } }, report,
      () => 'https://ref.example')
    handlers[0]!({ fullPath: '/' }, { fullPath: '' })
    expect(report).toHaveBeenCalledWith('/', 'https://ref.example')
  })

  it('reportInitialPageView 用 currentRoute 作为首屏', () => {
    const report = vi.fn()
    const router: PVRouter = { afterEach: () => {}, currentRoute: { value: { fullPath: '/space/7' } } }
    reportInitialPageView(router, report, () => 'https://ref.example')
    expect(report).toHaveBeenCalledWith('/space/7', 'https://ref.example')
  })

  it('插件把 router.afterEach 与 app:mounted 接到 tracker', async () => {
    vi.stubGlobal('defineNuxtPlugin', (fn: (app: any) => void) => fn)
    const plugin = (await import('./tracking.client')).default as (app: any) => void
    const afterEach = vi.fn()
    const hook = vi.fn()
    plugin({ $router: { afterEach, currentRoute: { value: { fullPath: '/' } } }, hook })
    expect(afterEach).toHaveBeenCalledTimes(1)
    const handler = afterEach.mock.calls[0]![0]
    handler({ fullPath: '/video/9' }, { fullPath: '/' })
    expect(trackPageView).toHaveBeenCalledWith('/video/9', '/')
    const mounted = hook.mock.calls.find((c) => c[0] === 'app:mounted')?.[1]
    expect(mounted).toBeTypeOf('function')
    mounted()
    expect(trackPageView).toHaveBeenCalledWith('/', expect.any(String))
    vi.unstubAllGlobals()
  })
})
