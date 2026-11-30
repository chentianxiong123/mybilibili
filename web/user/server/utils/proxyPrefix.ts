/**
 * Nuxt 内部代理前缀（纯逻辑，不依赖 h3，便于单测）。
 *
 * ingress 把 PathPrefix(`/api/`) 以 priority 5 直连 core，而 core 只有 /api/v1/*，
 * 所以旧 teriteri 风格路径（/video/random/visitor 等）经 /api 发出时根本到不了
 * PATH_MAP。改用 /__api_proxy/*：ingress 没有匹配规则，落到默认 web 路由，
 * 由 server/routes/__api_proxy/[...path].ts 接管并改写转发。
 */
export const LEGACY_PROXY_PREFIX = '/__api_proxy'

/** 从 URL 中剥掉 Nuxt 代理前缀或 /api(/v1) 前缀，得到 teriteri 风格路径。 */
export function stripProxyPrefix(path: string): { teriteriUrl: string; proxyPrefix: string } {
  if (path === LEGACY_PROXY_PREFIX || path.startsWith(LEGACY_PROXY_PREFIX + '/')) {
    return { teriteriUrl: path.slice(LEGACY_PROXY_PREFIX.length) || '/', proxyPrefix: LEGACY_PROXY_PREFIX }
  }
  if (path.startsWith('/api/')) {
    // 兼容 /api/v1/xxx（client.ts 用 /api/v1）与 /api/xxx（teriteri 旧调用）
    const apiPrefix = path.startsWith('/api/v1/') ? '/api/v1' : '/api'
    return { teriteriUrl: path.slice(apiPrefix.length) || '/', proxyPrefix: apiPrefix }
  }
  return { teriteriUrl: '', proxyPrefix: '' }
}
