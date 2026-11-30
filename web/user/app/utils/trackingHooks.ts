/**
 * PV 上报的可测试核心：把路由变化翻译成 page_view。
 * Nuxt 插件只负责接线，逻辑放这里以便 vitest 直接单测（无需模拟 Nuxt 运行时）。
 */
export interface PVRoute {
  fullPath: string
}

export interface PVRouter {
  afterEach(handler: (to: PVRoute, from: PVRoute) => void): void | (() => void)
  currentRoute?: { value?: PVRoute }
}

export type PVReporter = (page: string, referrer: string) => void

/**
 * 注册 afterEach，返回注销函数（HMR/测试时避免重复注册）。
 * 来源优先取上一个路由（SPA 内部跳转），首次进入才用 document.referrer。
 */
export function attachPageViewTracking(
  router: PVRouter,
  report: PVReporter,
  getReferrer: () => string
): () => void {
  const off = router.afterEach((to, from) => {
    report(to.fullPath || '/', from?.fullPath || getReferrer())
  })
  return typeof off === 'function' ? off : () => {}
}

/** 首屏 PV（afterEach 不会为初始导航触发）。 */
export function reportInitialPageView(router: PVRouter, report: PVReporter, getReferrer: () => string): void {
  const path = router.currentRoute?.value?.fullPath
  report(path || (typeof window !== 'undefined' ? window.location.pathname + window.location.search : '/') || '/', getReferrer())
}
