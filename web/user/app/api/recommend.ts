import api from './client'

/**
 * 推荐相关API
 *
 * 后端实际存在的路由只有：/recommend/related/{id}、/recommend/for-you、/recommend/hot。
 * 下面的 *Deprecated 别名保留是为了兼容旧调用方，统一转发到真实路由；
 * 新代码请直接调用 getRelatedVideos / getRecommendedVideos / getHotVideos。
 */
export const recommendApi = {
  /**
   * 获取相关视频推荐
   * @param {number} videoId - 稿件ID
   * @param {number} size - 返回数量，默认8
   */
  getRelatedVideos: (videoId, size = 8) => {
    return api.get(`/recommend/related/${videoId}?size=${size}`)
  },

  /**
   * 获取热门视频
   * @param {number} categoryId - 分类ID，不传则获取全站热门
   * @param {number} size - 返回数量，默认10
   */
  getHotVideos: (categoryId, size = 10) => {
    let url = `/recommend/hot?size=${size}`
    if (categoryId) {
      url += `&categoryId=${categoryId}`
    }
    return api.get(url)
  },

  /**
   * 获取个性化推荐视频（后端按用户画像做 category/tag 召回）
   * @param {number} size - 返回数量，默认10
   */
  getRecommendedVideos: (size = 10) => {
    return api.get(`/recommend/for-you?size=${size}`)
  },

  /** @deprecated 后端无 /recommend/behavior，改用 getRecommendedVideos（for-you 已消费画像）。 */
  getBehaviorBasedRecommendations: (size = 10) => recommendApi.getRecommendedVideos(size),

  /** @deprecated 后端无 /recommend/collaborative（未实现协同过滤），改用 getRecommendedVideos。 */
  getCollaborativeRecommendations: (size = 10) => recommendApi.getRecommendedVideos(size),

  /** @deprecated 后端无 /recommend/content/{id}，改用 getRelatedVideos（related 已按分类/标签召回）。 */
  getContentBasedRecommendations: (videoId, size = 8) => recommendApi.getRelatedVideos(videoId, size),

  /** @deprecated 后端无 /recommend/guess-you-like，改用 getRecommendedVideos。 */
  getGuessYouLike: (size = 12) => recommendApi.getRecommendedVideos(size),

  /** @deprecated 后端无 /recommend/realtime-hot，改用 getHotVideos。 */
  getRealtimeHot: (size = 10) => recommendApi.getHotVideos(null, size),

  /** @deprecated 后端无 /recommend/category-hot，改用 getHotVideos(categoryId)。 */
  getCategoryHot: (size = 5) => recommendApi.getHotVideos(null, size)
}

export default recommendApi
