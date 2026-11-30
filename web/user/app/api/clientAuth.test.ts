import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

const mocks = vi.hoisted(() => ({
  clearAuthSession: vi.fn(),
  resetAuthState: vi.fn(),
  clearServerSession: vi.fn(),
}))

vi.mock('@/utils/auth', () => ({
  clearAuthSession: mocks.clearAuthSession,
  hasAuthSession: vi.fn(() => true),
  hasAdminSession: vi.fn(() => false),
}))

vi.mock('@/utils/authState', () => ({
  resetAuthState: mocks.resetAuthState,
}))

vi.mock('@/api/session', () => ({
  clearServerSession: mocks.clearServerSession.mockResolvedValue(undefined),
}))

vi.mock('element-plus', () => ({
  ElMessage: { error: vi.fn() },
}))

import apiClient, { endSession } from './client'

describe('api client 401 会话清理', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('endSession 同时清可读凭证、Pinia 副本和后端 cookie', () => {
    endSession()
    expect(mocks.clearAuthSession).toHaveBeenCalledTimes(1)
    expect(mocks.resetAuthState).toHaveBeenCalledTimes(1)
    expect(mocks.clearServerSession).toHaveBeenCalledTimes(1)
  })

  it('浏览器基址走 ingress 可直连的 /api/v1（真实后端接口）', () => {
    expect(apiClient.defaults.baseURL).toBe('/api/v1')
  })
})
