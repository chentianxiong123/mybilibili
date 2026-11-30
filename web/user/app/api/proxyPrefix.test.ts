import { describe, it, expect } from 'vitest'
import { stripProxyPrefix, LEGACY_PROXY_PREFIX } from '../../server/utils/proxyPrefix'

describe('Nuxt 内部 API 代理前缀挂载点', () => {
  it('使用 /__api_proxy，不与 ingress 的 /api/ 直连 core 规则冲突', () => {
    expect(LEGACY_PROXY_PREFIX).toBe('/__api_proxy')
  })

  it('从 /__api_proxy/<legacy-path> 剥出 teriteri 路径交给 PATH_MAP 改写', () => {
    expect(stripProxyPrefix('/__api_proxy/video/random/visitor')).toEqual({
      teriteriUrl: '/video/random/visitor',
      proxyPrefix: '/__api_proxy',
    })
  })

  it('兼容 Nuxt 内部 /api/v1 与旧 /api 入口', () => {
    expect(stripProxyPrefix('/api/v1/video/random/visitor').teriteriUrl).toBe('/video/random/visitor')
    expect(stripProxyPrefix('/api/video/random/visitor').teriteriUrl).toBe('/video/random/visitor')
  })

  it('其它路径不进入代理', () => {
    expect(stripProxyPrefix('/video/random/visitor').proxyPrefix).toBe('')
  })
})
