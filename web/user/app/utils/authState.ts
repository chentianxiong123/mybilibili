import { hasAuthSession } from '@/utils/auth'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'

/** pinia-plugin-persistedstate 为 user store 使用的 localStorage key。 */
export const USER_STORE_PERSIST_KEY = 'userStore'

/**
 * 登录态只有一个权威来源：hasAuthSession()（HttpOnly cookie 下发的 user_info +
 * localStorage 的 user）。其余三套（app.isLogin、user.isLoggedIn、useAuth）都是
 * 派生副本。会话失效时必须把副本连同持久化一起清掉，否则刷新后 userStore 仍
 * 从 localStorage 恢复 isLoggedIn=true，出现"已登录"幻觉。
 */
export function clearPersistedUserStore() {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.removeItem(USER_STORE_PERSIST_KEY)
  } catch (e) {
    console.warn('清理 userStore 持久化状态失败:', e)
  }
}

/** 401 / 主动登出：清空所有登录态副本 + 持久化数据。 */
export function resetAuthState() {
  try {
    const appStore = useAppStore()
    appStore.initData()
    appStore.isLoading = false
    if (appStore.ws) {
      try { appStore.ws.close() } catch (e) { console.warn('关闭 WebSocket 失败:', e) }
      appStore.setWebSocket(null)
    }
  } catch (e) {
    console.warn('清理 app store 登录态失败:', e)
  }

  try {
    const userStore = useUserStore() as any
    if (typeof userStore.resetAuth === 'function') {
      userStore.resetAuth()
    } else {
      userStore.isLoggedIn = false
      userStore.userInfo = {}
    }
  } catch (e) {
    console.warn('清理 user store 登录态失败:', e)
  }

  clearPersistedUserStore()
}

/** 应用启动时把三份状态对齐到权威来源；无会话时顺手清掉残留的持久化状态。 */
export function syncAuthState() {
  const authed = hasAuthSession()
  if (!authed) {
    resetAuthState()
    return
  }
  try { useAppStore().isLogin = true } catch (e) { console.warn('同步 app 登录态失败:', e) }
  try { (useUserStore() as any).isLoggedIn = true } catch (e) { console.warn('同步 user 登录态失败:', e) }
}
