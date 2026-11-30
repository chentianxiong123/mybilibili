import request from './client'

/** 近 days 天按 event + page 分组的埋点分布（后端 GET /api/v1/admin/tracking/stats）。 */
export function getTrackingStats(days = 7) {
  return request({ url: '/admin/tracking/stats', method: 'get', params: { days } })
}
