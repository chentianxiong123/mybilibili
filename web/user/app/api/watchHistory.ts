import api from './client'

/**
 * 浏览历史相关 API。
 *
 * 后端（services/core/internal/social/dynamic_handler.go:handleWatchHistory）只有
 * GET /watch-history（分页读）、POST /watch-history（按 manuscript_id /
 * progress_seconds  upsert）、DELETE /watch-history[/id]（单条或清空）。
 * 下列旧 teriteri 接口在后端不存在：
 *   batch-delete / stats / today-time / continue-watching / check / progress
 * 这些方法改为基于真实列表在前端本地计算，或复用 POST upsert，避免发无效请求。
 */

interface WatchHistoryItem {
  id?: number
  videoId?: number
  manuscriptId?: number
  progressSeconds?: number
  watchedAt?: string
  video?: any
}

/** 后端 GET 的响应体：{code, data: WatchHistoryItem[]}。 */
function historyListFromResponse(res: any): WatchHistoryItem[] {
  const body = res && typeof res === 'object' && 'code' in res ? res : { code: 200, data: res }
  if (body.code !== undefined && body.code !== 200) return []
  const list = Array.isArray(body) ? body : (body.data || [])
  return Array.isArray(list) ? list : []
}

/** 拉取足够多的历史记录，供本地统计使用（不触及任何不存在的后端路由）。 */
async function fetchAllHistory(): Promise<WatchHistoryItem[]> {
  const res = await api.get('/watch-history?page=1&size=1000')
  return historyListFromResponse(res)
}

function isToday(value?: string): boolean {
  if (!value) return false
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return false
  const now = new Date()
  return d.getFullYear() === now.getFullYear() && d.getMonth() === now.getMonth() && d.getDate() === now.getDate()
}

function itemId(item: WatchHistoryItem): number | undefined {
  return item.manuscriptId ?? item.videoId ?? item.video?.manuscriptId
}

export const watchHistoryApi = {
  /**
   * 获取浏览历史列表（真实后端接口）
   */
  getWatchHistory: (page = 1, size = 20) => {
    return api.get(`/watch-history?page=${page}&size=${size}`)
  },

  /**
   * 记录浏览历史（POST /watch-history）。
   * 后端读 snake_case 查询参数：manuscript_id / progress_seconds；
   * video_duration 仅为兼容旧调用方透传（后端忽略），不再使用 camelCase。
   */
  recordWatchHistory: (videoId, progress, manuscriptId, duration) => {
    const params = {
      manuscript_id: manuscriptId || videoId,
      progress_seconds: progress || 0,
      video_duration: duration || progress || 0,
    }
    return api.post('/watch-history', null, { params })
  },

  /** 清空浏览历史（真实后端接口 DELETE /watch-history） */
  clearWatchHistory: () => {
    return api.delete('/watch-history')
  },

  /** 删除单条浏览历史（真实后端接口 DELETE /watch-history/{id}） */
  deleteWatchHistory: (id) => {
    return api.delete(`/watch-history/${id}`)
  },

  /**
   * 批量删除。后端没有 /watch-history/batch-delete，
   * 改为对每条记录调用真实的单条 DELETE。
   */
  batchDeleteWatchHistory: async (ids: number[]) => {
    const results = await Promise.all(ids.map(id => api.delete(`/watch-history/${id}`)))
    return { code: 200, data: results, message: 'ok' } as any
  },

  /**
   * 观看统计。后端没有 /watch-history/stats，改为从历史列表本地计算。
   */
  getWatchHistoryStats: async () => {
    const list = await fetchAllHistory()
    const totalProgress = list.reduce((sum, item) => sum + (item.progressSeconds || 0), 0)
    return {
      code: 200,
      data: {
        total: list.length,
        watched: list.filter(item => (item.progressSeconds || 0) > 0).length,
        todayCount: list.filter(item => isToday(item.watchedAt)).length,
        totalProgressSeconds: totalProgress,
      },
      message: 'ok',
    } as any
  },

  /**
   * 继续观看列表。后端没有 /watch-history/continue-watching，本地按进度筛选。
   */
  getContinueWatching: async (size = 10) => {
    const list = await fetchAllHistory()
    const continuing = list
      .filter(item => (item.progressSeconds || 0) > 0)
      .sort((a, b) => String(b.watchedAt || '').localeCompare(String(a.watchedAt || '')))
      .slice(0, size)
    return { code: 200, data: continuing, message: 'ok' } as any
  },

  /**
   * 今日观看时长（秒）。后端没有 /watch-history/today-time，本地按 watchedAt 汇总。
   */
  getTodayWatchTime: async () => {
    const list = await fetchAllHistory()
    const seconds = list
      .filter(item => isToday(item.watchedAt))
      .reduce((sum, item) => sum + (item.progressSeconds || 0), 0)
    return { code: 200, data: seconds, message: 'ok' } as any
  },

  /**
   * 是否已观看。后端没有 /watch-history/check/{id}，本地在列表里查找。
   */
  checkWatchStatus: async (videoId) => {
    const list = await fetchAllHistory()
    const found = list.find(item => itemId(item) === Number(videoId))
    return { code: 200, data: found || null, message: 'ok' } as any
  },

  /**
   * 更新观看进度。后端没有 PUT /watch-history/progress，
   * 复用真实存在的 POST /watch-history（upsert），参数同样用 snake_case。
   */
  updateProgress: (videoId, progress) => {
    return api.post('/watch-history', null, {
      params: { manuscript_id: videoId, progress_seconds: progress },
    })
  }
}

export default watchHistoryApi
