import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

const mocks = vi.hoisted(() => ({
  hasAuthSession: vi.fn(() => false),
  clearAuthSession: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  default: { get: vi.fn().mockResolvedValue({ code: 401 }) },
  userApi: { login: vi.fn(), register: vi.fn(), getUserById: vi.fn(), updateUser: vi.fn() },
  captchaApi: {},
  emailCodeApi: {},
}))

vi.mock('@/api/session', () => ({ clearServerSession: vi.fn().mockResolvedValue(undefined) }))

vi.mock('@/utils/auth', () => ({
  hasAuthSession: mocks.hasAuthSession,
  clearAuthSession: mocks.clearAuthSession,
  getStoredUser: vi.fn(() => null),
  getCurrentUserId: vi.fn(() => null),
  setAuthSession: vi.fn(),
  scrubCredentials: vi.fn((v: any) => v),
}))

vi.mock('element-plus', () => ({ ElMessage: { error: vi.fn() } }))

import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { resetAuthState, syncAuthState, clearPersistedUserStore, USER_STORE_PERSIST_KEY } from './authState'

describe('登录态统一 / 401 清状态', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('resetAuthState 清空 app.isLogin 与 user.isLoggedIn', () => {
    const appStore = useAppStore()
    const userStore = useUserStore() as any
    appStore.isLogin = true
    appStore.user = { uid: 1 }
    userStore.isLoggedIn = true
    userStore.userInfo.username = 'test'
    localStorage.setItem(USER_STORE_PERSIST_KEY, JSON.stringify({ isLoggedIn: true }))

    resetAuthState()

    expect(appStore.isLogin).toBe(false)
    expect(appStore.user).toEqual({})
    expect(userStore.isLoggedIn).toBe(false)
    expect(userStore.userInfo.username).toBe('')
    expect(localStorage.getItem(USER_STORE_PERSIST_KEY)).toBe(null)
  })

  it('syncAuthState 无会话时清掉残留的持久化登录态', () => {
    mocks.hasAuthSession.mockReturnValue(false)
    const appStore = useAppStore()
    const userStore = useUserStore() as any
    appStore.isLogin = true
    userStore.isLoggedIn = true
    localStorage.setItem(USER_STORE_PERSIST_KEY, JSON.stringify({ isLoggedIn: true }))

    syncAuthState()

    expect(appStore.isLogin).toBe(false)
    expect(userStore.isLoggedIn).toBe(false)
    expect(localStorage.getItem(USER_STORE_PERSIST_KEY)).toBe(null)
  })

  it('clearPersistedUserStore 不影响其它 localStorage 数据', () => {
    localStorage.setItem('unrelated', 'keep-me')
    localStorage.setItem(USER_STORE_PERSIST_KEY, 'drop-me')
    clearPersistedUserStore()
    expect(localStorage.getItem('unrelated')).toBe('keep-me')
    expect(localStorage.getItem(USER_STORE_PERSIST_KEY)).toBe(null)
  })
})
