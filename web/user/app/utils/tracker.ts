/**
 * 轻量前端埋点 SDK：PV / 点击 / 曝光。
 *
 * 设计取舍：
 * - 内存队列 + 定时(5s)/定量(10 条) flush，优先 navigator.sendBeacon，回退 fetch keepalive；
 * - 失败最多重试 1 次，随后 console.warn 并丢弃：埋点是旁路链路，永不阻塞业务；
 * - 只上报调用方显式传入的 props，且按键白名单过滤敏感字段/非基础类型，
 *   不监听键盘、不读取表单内容；
 * - 默认 endpoint 走 Nuxt 内部代理 /__api_proxy/track → core 的 /api/v1/track。
 */
export type TrackingEvent = 'page_view' | 'click' | 'impression'

export interface TrackPayload {
  event: TrackingEvent
  page: string
  target?: string
  props?: Record<string, string | number | boolean>
  session_id: string
  occurred_at: string
}

export interface FetchResponse {
  ok: boolean
  status: number
}
export type FetchLike = (url: string, body: string) => Promise<FetchResponse>

export interface TrackerOptions {
  endpoint?: string
  maxBatch?: number
  flushIntervalMs?: number
  sendBeacon?: (url: string, body: Blob) => boolean
  fetchImpl?: FetchLike
  now?: () => Date
  warn?: (message: string) => void
}

export interface Tracker {
  readonly sessionId: string
  readonly pending: readonly TrackPayload[]
  track(event: TrackingEvent, page: string, target?: string, props?: Record<string, unknown>): void
  trackPageView(page: string, referrer?: string): void
  trackClick(target: string, props?: Record<string, unknown>): void
  trackImpression(target: string, props?: Record<string, unknown>): void
  flush(): Promise<void>
  destroy(): void
}

const SESSION_KEY = 'mb_tracking_session_id'
const SENSITIVE_KEY = /(pass(word|wd)?|token|secret|authorization|cookie|email|phone|mobile|idcard|card|ssn|key|credential|input|content|text)/i
const MAX_PROPS_KEYS = 16
const MAX_PROPS_BYTES = 4096

function buildSessionId(): string {
  const c = globalThis.crypto as Crypto | undefined
  if (c && typeof c.randomUUID === 'function') return c.randomUUID()
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`
}

/** 匿名用户 ID：localStorage 持久化，登录后沿用同一个，不随身份切换而变。 */
export function getSessionId(): string {
  try {
    if (typeof localStorage !== 'undefined') {
      const saved = localStorage.getItem(SESSION_KEY)
      if (saved) return saved
      const id = buildSessionId()
      localStorage.setItem(SESSION_KEY, id)
      return id
    }
  } catch {
    // 隐私模式/存储配额不足：退化为进程内 ID，不影响埋点本身。
  }
  return buildSessionId()
}

/** 只保留标量、非敏感键；嵌套对象/数组/函数一律丢弃。 */
export function sanitizeProps(props?: Record<string, unknown>): Record<string, string | number | boolean> | undefined {
  if (!props || typeof props !== 'object' || Array.isArray(props)) return undefined
  const out: Record<string, string | number | boolean> = {}
  for (const [key, value] of Object.entries(props).slice(0, MAX_PROPS_KEYS)) {
    if (SENSITIVE_KEY.test(key)) continue
    if (typeof value === 'string') out[key] = value.slice(0, 128)
    else if (typeof value === 'number' && Number.isFinite(value)) out[key] = value
    else if (typeof value === 'boolean') out[key] = value
  }
  if (Object.keys(out).length === 0) return undefined
  if (JSON.stringify(out).length > MAX_PROPS_BYTES) return undefined
  return out
}

function currentPage(): string {
  if (typeof window === 'undefined' || !window.location) return '/'
  return `${window.location.pathname || '/'}${window.location.search || ''}`
}

export function createTracker(options: TrackerOptions = {}): Tracker {
  const endpoint = options.endpoint || '/__api_proxy/track'
  const maxBatch = options.maxBatch && options.maxBatch > 0 ? options.maxBatch : 10
  const interval = options.flushIntervalMs && options.flushIntervalMs > 0 ? options.flushIntervalMs : 5000
  const now = options.now || (() => new Date())
  const warn = options.warn || ((msg: string) => console.warn(msg))
  const queue: TrackPayload[] = []
  const sessionId = getSessionId()
  let timer: ReturnType<typeof setInterval> | undefined
  let destroyed = false

  const beacon = options.sendBeacon || ((url: string, body: Blob) =>
    typeof navigator !== 'undefined' && typeof navigator.sendBeacon === 'function'
      ? navigator.sendBeacon(url, body)
      : false)
  const doFetch = options.fetchImpl || ((url: string, body: string) =>
    fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body,
      keepalive: true,
      credentials: 'same-origin'
    }))

  async function send(batch: TrackPayload[]): Promise<void> {
    const body = JSON.stringify({ events: batch })
    try {
      if (beacon(endpoint, new Blob([body], { type: 'application/json' }))) return
    } catch (e) {
      warn(`[tracking] sendBeacon failed: ${String(e)}`)
    }
    // sendBeacon 不可用/排队失败 → fetch keepalive，失败最多重试 1 次。
    for (let attempt = 0; attempt < 2; attempt++) {
      try {
        const res = await doFetch(endpoint, body)
        if (res.ok) return
        warn(`[tracking] HTTP ${res.status}`)
      } catch (e) {
        warn(`[tracking] network error: ${String(e)}`)
      }
    }
    warn(`[tracking] dropped ${batch.length} event(s) after 1 retry`)
  }

  function flush(): Promise<void> {
    if (queue.length === 0) return Promise.resolve()
    const batch = queue.splice(0, queue.length)
    return send(batch)
  }

  function startTimer(): void {
    if (destroyed || timer !== undefined) return
    timer = setInterval(() => { void flush() }, interval)
  }

  function track(event: TrackingEvent, page: string, target?: string, props?: Record<string, unknown>): void {
    if (destroyed || typeof window === 'undefined') return
    const payload: TrackPayload = {
      event,
      page: String(page || '/').slice(0, 255),
      session_id: sessionId,
      occurred_at: now().toISOString()
    }
    if (target) payload.target = String(target).slice(0, 255)
    const clean = sanitizeProps(props)
    if (clean) payload.props = clean
    queue.push(payload)
    startTimer()
    if (queue.length >= maxBatch) void flush()
  }

  return {
    sessionId,
    get pending() { return queue as readonly TrackPayload[] },
    track,
    trackPageView(page, referrer) {
      // referrer 去掉 query/hash，避免把搜索词/令牌等 URL 参数写进埋点。
      const cleanReferrer = referrer ? referrer.split(/[?#]/)[0] : ''
      track('page_view', page, undefined, cleanReferrer ? { referrer: cleanReferrer } : undefined)
    },
    trackClick(target, props) {
      track('click', currentPage(), target, props)
    },
    trackImpression(target, props) {
      track('impression', currentPage(), target, props)
    },
    flush,
    destroy() {
      destroyed = true
      if (timer !== undefined) {
        clearInterval(timer)
        timer = undefined
      }
    }
  }
}

/** 全站单例：插件/指令/组件共用一条队列与 session。 */
export const tracker = createTracker()

export const track = (...args: Parameters<Tracker['track']>) => tracker.track(...args)
export const trackPageView = (...args: Parameters<Tracker['trackPageView']>) => tracker.trackPageView(...args)
export const trackClick = (...args: Parameters<Tracker['trackClick']>) => tracker.trackClick(...args)
export const trackImpression = (...args: Parameters<Tracker['trackImpression']>) => tracker.trackImpression(...args)
export const flushTracker = () => tracker.flush()

// 页面隐藏/卸载时用 sendBeacon 送出残余事件；pagehide 覆盖 bfcache 场景。
if (typeof window !== 'undefined') {
  window.addEventListener('pagehide', () => { void tracker.flush() })
}
