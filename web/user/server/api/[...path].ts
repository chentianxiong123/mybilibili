// 旧 teriteri 风格请求的 Nuxt 内部代理入口之一（/api/*）。
// 注意：生产 ingress 把 /api/ 直连 core，因此新代码统一走 /__api_proxy/*，
// 见 server/routes/__api_proxy/[...path].ts。本文件保留给历史调用方使用。
export { default } from '../utils/teriteriProxy'
