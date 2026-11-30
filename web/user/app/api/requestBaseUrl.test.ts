import { describe, it, expect, vi, beforeEach } from 'vitest'

const mocks = vi.hoisted(() => ({
  create: vi.fn(),
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  delete: vi.fn(),
  request: vi.fn(),
  responseUse: vi.fn(),
  clearAuthSession: vi.fn(),
  resetAuthState: vi.fn(),
}))

vi.mock('@/utils/auth', () => ({ clearAuthSession: mocks.clearAuthSession }))

vi.mock('@/utils/authState', () => ({ resetAuthState: mocks.resetAuthState }))

vi.mock('axios', () => {
  const instance = {
    get: mocks.get,
    post: mocks.post,
    put: mocks.put,
    delete: mocks.delete,
    request: mocks.request,
    interceptors: {
      request: { use: vi.fn() },
      response: { use: mocks.responseUse },
    },
    defaults: {},
  }
  const axiosFn: any = vi.fn()
  axiosFn.create = mocks.create.mockReturnValue(instance)
  return { default: axiosFn, ...axiosFn }
})

vi.mock('@/stores/app', () => ({
  useAppStore: vi.fn(() => null),
}))

import { LEGACY_API_BASE_URL, get, post, put, del, request } from '@/shared/network/request'

describe('legacy request 实例的 baseURL', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.create.mockReturnValue({
      get: mocks.get,
      post: mocks.post,
      put: mocks.put,
      delete: mocks.delete,
      request: mocks.request,
      interceptors: { request: { use: vi.fn() }, response: { use: mocks.responseUse } },
      defaults: {},
    })
  })

  it('常量是 Nuxt 内部代理前缀，不会被 ingress 的 /api/ 规则劫持', () => {
    expect(LEGACY_API_BASE_URL).toBe('/__api_proxy')
    expect(LEGACY_API_BASE_URL).not.toBe('/api')
  })

  it('get/post/put/del/request 五个实例都走 /__api_proxy', async () => {
    await get('/video/random/visitor')
    await post('/comment/add', {})
    await put('/favorite/update/1', {})
    await del('/favorite/delete/1')
    await request({ method: 'DELETE', url: '/manuscript/1/like' })

    expect(mocks.create).toHaveBeenCalledTimes(5)
    for (const [config] of mocks.create.mock.calls) {
      expect(config.baseURL).toBe('/__api_proxy')
    }
  })

  it('401 读接口在降级为空数据的同时清凭证与 Pinia 状态', async () => {
    // 让 axios.create 注册响应拦截器，再取出 error handler 直接模拟 401
    await get('/some-read')
    const [, onError] = mocks.responseUse.mock.calls[mocks.responseUse.mock.calls.length - 1]
    const err = {
      response: { status: 401, headers: {}, data: {} },
      config: { method: 'get' },
    }
    const res = await onError(err)
    expect(res.data).toEqual({ code: 401, data: [], message: '请先登录' })
    expect(mocks.clearAuthSession).toHaveBeenCalled()
    expect(mocks.resetAuthState).toHaveBeenCalled()
  })
})
