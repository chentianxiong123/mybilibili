import { describe, it, expect, vi, beforeEach } from 'vitest'

const mocks = vi.hoisted(() => ({
  apiGet: vi.fn(),
  apiPost: vi.fn(),
  apiPut: vi.fn(),
  apiDelete: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  default: Object.assign(vi.fn(), {
    get: mocks.apiGet,
    post: mocks.apiPost,
    put: mocks.apiPut,
    delete: mocks.apiDelete,
  }),
}))

import { watchHistoryApi } from './watchHistory'

describe('watchHistory api', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('getWatchHistory 默认分页（真实后端接口）', async () => {
    mocks.apiGet.mockResolvedValueOnce({ code: 200, data: [] })
    await watchHistoryApi.getWatchHistory()
    expect(mocks.apiGet).toHaveBeenCalledWith('/watch-history?page=1&size=20')
  })

  it('getWatchHistory 自定义分页', async () => {
    mocks.apiGet.mockResolvedValueOnce({ code: 200, data: [] })
    await watchHistoryApi.getWatchHistory(2, 50)
    expect(mocks.apiGet).toHaveBeenCalledWith('/watch-history?page=2&size=50')
  })

  it('recordWatchHistory 使用后端认识的 snake_case 参数', async () => {
    mocks.apiPost.mockResolvedValueOnce({ code: 200 })
    await watchHistoryApi.recordWatchHistory(11, 100, 22, 200)
    expect(mocks.apiPost).toHaveBeenCalledWith('/watch-history', null, {
      params: { manuscript_id: 22, progress_seconds: 100, video_duration: 200 },
    })
  })

  it('recordWatchHistory 没有 manuscriptId 时回退到 videoId，缺省秒数回退 0', async () => {
    mocks.apiPost.mockResolvedValueOnce({ code: 200 })
    await watchHistoryApi.recordWatchHistory(11, undefined, undefined, undefined)
    expect(mocks.apiPost).toHaveBeenCalledWith('/watch-history', null, {
      params: { manuscript_id: 11, progress_seconds: 0, video_duration: 0 },
    })
  })

  it('clearWatchHistory / deleteWatchHistory 走真实删除接口', async () => {
    mocks.apiDelete.mockResolvedValue({ code: 200 })
    await watchHistoryApi.clearWatchHistory()
    await watchHistoryApi.deleteWatchHistory(7)
    expect(mocks.apiDelete.mock.calls.map(c => c[0])).toEqual([
      '/watch-history',
      '/watch-history/7',
    ])
  })

  it('batchDeleteWatchHistory 不调用不存在的 batch-delete，逐条调用单条 DELETE', async () => {
    mocks.apiDelete.mockResolvedValue({ code: 200 })
    const result = await watchHistoryApi.batchDeleteWatchHistory([1, 2, 3])
    expect(mocks.apiDelete.mock.calls.map(c => c[0])).toEqual([
      '/watch-history/1',
      '/watch-history/2',
      '/watch-history/3',
    ])
    expect(mocks.apiPost).not.toHaveBeenCalled()
    expect(result.code).toBe(200)
  })

  const today = new Date().toISOString()

  it('getWatchHistoryStats 从列表本地计算，不发 /stats 请求', async () => {
    mocks.apiGet.mockResolvedValueOnce({
      code: 200,
      data: [
        { manuscriptId: 1, progressSeconds: 30, watchedAt: today },
        { manuscriptId: 2, progressSeconds: 0, watchedAt: '2020-01-01T00:00:00Z' },
      ],
    })
    const stats = await watchHistoryApi.getWatchHistoryStats()
    expect(mocks.apiGet.mock.calls[0][0]).toBe('/watch-history?page=1&size=1000')
    expect(mocks.apiGet.mock.calls[0][0]).not.toContain('/stats')
    expect(stats.data).toEqual({
      total: 2,
      watched: 1,
      todayCount: 1,
      totalProgressSeconds: 30,
    })
  })

  it('getContinueWatching 本地过滤未看完的记录，不发无效请求', async () => {
    mocks.apiGet.mockResolvedValueOnce({
      code: 200,
      data: [
        { manuscriptId: 1, progressSeconds: 0, watchedAt: '2026-01-02T00:00:00Z' },
        { manuscriptId: 2, progressSeconds: 50, watchedAt: '2026-01-03T00:00:00Z' },
      ],
    })
    const res = await watchHistoryApi.getContinueWatching(1)
    expect(res.data).toHaveLength(1)
    expect(res.data[0].manuscriptId).toBe(2)
    expect(mocks.apiGet.mock.calls[0][0]).not.toContain('continue-watching')
  })

  it('getTodayWatchTime 本地汇总今日进度，不发 /today-time 请求', async () => {
    mocks.apiGet.mockResolvedValueOnce({
      code: 200,
      data: [
        { progressSeconds: 20, watchedAt: today },
        { progressSeconds: 100, watchedAt: '2020-01-01T00:00:00Z' },
      ],
    })
    const res = await watchHistoryApi.getTodayWatchTime()
    expect(res.data).toBe(20)
    expect(mocks.apiGet.mock.calls[0][0]).not.toContain('today-time')
  })

  it('checkWatchStatus 本地查找，不发 /check/{id} 请求', async () => {
    mocks.apiGet.mockResolvedValueOnce({
      code: 200,
      data: [{ manuscriptId: 5, progressSeconds: 12, watchedAt: today }],
    })
    const found = await watchHistoryApi.checkWatchStatus(5)
    expect(found.data.manuscriptId).toBe(5)
    expect(mocks.apiGet.mock.calls[0][0]).not.toContain('/check/')
  })

  it('updateProgress 复用 POST upsert，参数 snake_case，不用不存在的 PUT /progress', async () => {
    mocks.apiPost.mockResolvedValueOnce({ code: 200 })
    await watchHistoryApi.updateProgress(5, 60)
    expect(mocks.apiPost).toHaveBeenCalledWith('/watch-history', null, {
      params: { manuscript_id: 5, progress_seconds: 60 },
    })
    expect(mocks.apiPut).not.toHaveBeenCalled()
  })
})
