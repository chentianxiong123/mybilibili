// 兼容 ingress 冲突的内部 API 代理入口：
// /__api_proxy/** 不被 traefik 的 PathPrefix(`/api/`) 匹配，
// 落到默认 web 路由后由 Nuxt 的该 handler 按 PATH_MAP 改写并转发到 Go 服务。
export { default } from '../../utils/teriteriProxy'
