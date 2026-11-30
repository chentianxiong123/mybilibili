import { trackPageView } from '~/utils/tracker'
import { attachPageViewTracking, reportInitialPageView } from '~/utils/trackingHooks'

// app/plugins/*.client.ts 由 Nuxt 自动注册（仅客户端）。
export default defineNuxtPlugin((nuxtApp) => {
  const router = nuxtApp.$router
  if (!router) return
  const referrer = () => (typeof document !== 'undefined' ? document.referrer || '' : '')
  attachPageViewTracking(router, trackPageView, referrer)
  nuxtApp.hook('app:mounted', () => {
    reportInitialPageView(router, trackPageView, referrer)
  })
})
