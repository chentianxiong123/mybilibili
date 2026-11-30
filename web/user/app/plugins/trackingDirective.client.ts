import { trackImpression } from '~/utils/tracker'

interface ImpressionBinding {
  target?: string
  props?: Record<string, unknown>
}

const observers = new WeakMap<Element, IntersectionObserver>()

/**
 * v-track-impression 指令：元素首次进入视口时报一次曝光。
 * 用法：v-track-impression="{ target: 'home_video_card', props: { manuscript_id: id } }"
 * 也支持字符串简写：v-track-impression="'home_video_card'"。
 * 没有 IntersectionObserver 的旧环境退化为挂载即上报，不阻断业务。
 */
export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.vueApp.directive('track-impression', {
    mounted(el: Element, binding: { value: string | ImpressionBinding }) {
      const raw = binding.value
      const cfg: ImpressionBinding = typeof raw === 'string' ? { target: raw } : raw || {}
      const target = cfg.target || 'impression'
      const props = cfg.props
      let fired = false
      const fire = () => {
        if (fired) return
        fired = true
        trackImpression(target, props)
      }
      if (typeof IntersectionObserver === 'undefined') {
        fire()
        return
      }
      const observer = new IntersectionObserver((entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            fire()
            observer.disconnect()
            observers.delete(el)
            break
          }
        }
      }, { threshold: 0.01 })
      observer.observe(el)
      observers.set(el, observer)
    },
    unmounted(el: Element) {
      observers.get(el)?.disconnect()
      observers.delete(el)
    }
  })
})
