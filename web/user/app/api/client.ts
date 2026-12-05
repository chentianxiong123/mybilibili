import axios from 'axios'
import { safeStorage } from '../utils/safeStorage'
import { ElMessage } from 'element-plus'
import {
  clearAuthSession,
  hasAuthSession,
  hasAdminSession,
  clearAdminSession
} from '../utils/auth'
import { clearServerSession } from './session'
import { resetAuthState } from '@/utils/authState'

// CSR(浏览器): 相对路径 → 走 traefik 80 (统一入口)
// SSR(服务器, 容器内): 直接访问 core 容器 (docker 与 k8s 服务名通用)
const api = axios.create({
  baseURL: process.server ? 'http://core:8080/api/v1' : '/api/v1',
  timeout: 30000,
  headers: { 'Content-Type': 'application/json' },
  withCredentials: true
}) as any

// ====== 短期 GET 缓存（仅公开只读接口，TTL 30s） ======
const cacheStore = new Map<string, { data: any; expires: number }>()
const CACHE_TTL = 30 * 1000
const CACHE_PATHS = ['/category', '/manuscript/recommended', '/manuscript/hot']

const cacheEnabled = (url: string) => CACHE_PATHS.some(p => url.includes(p))
const cacheKeyFor = (method: string, url: string, params: any) =>
  `${method}:${url}:${params ? JSON.stringify(params) : ''}`

const clearCacheFor = (url: string) => {
  if (!cacheEnabled(url)) return
  ;[...cacheStore.keys()].forEach(key => {
    if (key.includes(url)) cacheStore.delete(key)
  })
}

// 会话终结：本地状态 + 服务端 HttpOnly cookie 一起清。
// 只清本地会出现"看着已登出、接口仍带凭证"的假登出。
export const endSession = () => {
  // 顺序：先让 hasAuthSession() 变 false，再把 Pinia（含持久化）副本对齐到 false
  clearAuthSession()
  resetAuthState()
  void clearServerSession()
}

// ====== 401 处理策略 ======
// 只有「确认凭证失效」才允许清会话：网络层失败（后端重启、代理抖动、DNS）不代表
// refreshToken 失效，之前在这里无条件 clearAuthSession 导致反复重启就掉登录。
const MAX_401_BEFORE_DROP = 3
let consecutive401 = 0

/** 记录一次确认的 401，连续达到阈值才判定凭证失效。网络错误一律返回 false。 */
function confirmAuthFailure(err: any): boolean {
  if (!err?.response) return false
  if (err.response.status !== 401) return false
  consecutive401 += 1
  return consecutive401 >= MAX_401_BEFORE_DROP
}

/** 任意请求成功即重置计数，避免跨时段的零散 401 累加误判。 */
function resetAuthFailure() {
  consecutive401 = 0
}

api.interceptors.request.use(
  config => {
    const url = config.url || ''
    const isImageRequest = url.includes('/covers/') || url.includes('/images/') || url.match(/\.(jpg|jpeg|png|gif|mp4)$/i)
    if (isImageRequest) return config

    // 凭证只存在于 HttpOnly cookie，同源请求由浏览器自动携带。
    // 这里刻意不设 Authorization：能被 JS 读出来塞头里的东西，XSS 也能读出来。

    if ((config.method || 'get').toLowerCase() === 'get' && cacheEnabled(url)) {
      const key = cacheKeyFor('get', url, config.params)
      const hit = cacheStore.get(key)
      if (hit && hit.expires > Date.now()) {
        config.adapter = async (opts: any) => ({ data: hit.data, status: 200, statusText: 'OK', headers: {}, config: opts, request: {} })
      }
    }
    return config
  },
  error => Promise.reject(error)
)

let isRefreshing = false
let failedQueue: Array<{ resolve: (token: string) => void; reject: (error: any) => void }> = []

const processQueue = (error: any, token: string | null = null) => {
  failedQueue.forEach(prom => {
    if (error) prom.reject(error)
    else prom.resolve(token!)
  })
  failedQueue = []
}

api.interceptors.response.use(
  response => {
    resetAuthFailure()
    const config = response.config
    const url = config?.url || ''
    const method = (config?.method || 'get').toLowerCase()
    if (method === 'get' && cacheEnabled(url) && !(config as any).fromCache) {
      cacheStore.set(cacheKeyFor('get', url, config.params), { data: response.data, expires: Date.now() + CACHE_TTL })
    }
    if (method !== 'get') {
      clearCacheFor(url)
    }
    return response.data
  },
  error => {
    const originalRequest = error.config

    if (error.response?.status === 401 && !originalRequest._retry) {
      if (hasAdminSession()) {
        clearAdminSession()
        if (import.meta.client) window.location.href = '/admin/login'
        return Promise.reject(error)
      }

      if (!hasAuthSession()) {
        // 没有 refresh token 就无法续签。但单次 401 未必是凭证失效（可能是后端
        // 重启瞬间返回 401），连续 3 次确认后才清会话。
        const isRead = (originalRequest.method || 'get').toLowerCase() === 'get'
        if (confirmAuthFailure(error)) {
          endSession()
          if (import.meta.client && isRead) {
            return Promise.resolve({ code: 401, data: [], message: '请先登录' })
          }
          return Promise.reject(error)
        }
        // 未确认失效：读接口优雅降级为空数据，写接口保持 reject 让调用方提示登录
        if (import.meta.client && isRead) {
          return Promise.resolve({ code: 401, data: [], message: '请先登录' })
        }
        return Promise.reject(error)
      }
      if (originalRequest.url === '/user/token/refresh') {
        // 服务端明确拒绝 refresh token → 凭证确实失效，立刻清
        resetAuthFailure()
        endSession()
        return Promise.reject(error)
      }

      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject })
        }).then(() => api(originalRequest)).catch(err => Promise.reject(err))
      }

      originalRequest._retry = true
      isRefreshing = true

      return new Promise((resolve, reject) => {
        // 刷新令牌是 HttpOnly cookie，body 里不带值——由服务端从 cookie 取
        api.post('/user/token/refresh', {})
          .then((res: any) => {
            if (res.code === 200 && res.data) {
              // 新令牌同样只落在 HttpOnly cookie，客户端不需要（也拿不到）它
              resetAuthFailure()
              processQueue(null, 'ok')
              resolve(api(originalRequest))
            } else {
              // 服务端明确返回非 200 → 凭证失效
              resetAuthFailure()
              endSession()
              processQueue(new Error('refresh failed'))
              reject(error)
            }
          })
          .catch(err => {
            // 关键：网络层失败（后端重启/代理抖动）不清会话，否则重启一次就掉登录。
            if (confirmAuthFailure(err)) {
              resetAuthFailure()
              endSession()
            }
            processQueue(err)
            reject(err)
          })
          .finally(() => { isRefreshing = false })
      })
    }

    if (error.response) {
      switch (error.response.status) {
        case 401:
          // 走到这里说明续签后仍 401，或该请求没进上面的续签分支。
          // 单次 401 不足以判定凭证失效（后端重启瞬间会返回 401），连续 3 次才清。
          if (hasAuthSession() && confirmAuthFailure(error)) {
            resetAuthFailure()
            endSession()
          }
          if (import.meta.client) {
            return Promise.resolve({ code: 401, data: error.response.data?.data || [], message: '请先登录' })
          }
          break
        case 403: if (import.meta.client) ElMessage.error('没有权限访问该资源'); break
        case 404: if (import.meta.client) ElMessage.error('请求的资源不存在'); break
        case 500: if (import.meta.client) ElMessage.error('服务器内部错误'); break
        default: if (import.meta.client) ElMessage.error(error.response.data?.message || '请求失败')
      }
    } else {
      if (import.meta.client) ElMessage.error('网络错误，请检查网络连接')
    }
    return Promise.reject(error)
  }
)

// 登录态与续期全部交给服务端：token 是 HttpOnly 的，客户端读不到 exp，
// 也就无法再"还剩多久"。IdentityMiddleware 在有效期不足 12h 时会顺手重签并回写
// cookie（滑动续期），401 时上面的拦截器再走一次 cookie 刷新兜底。
// 既然每次请求都会被服务端续期，客户端定时器只会白白消耗刷新令牌（轮换是有状态的）。

export const captchaApi = {
  newCaptcha: () => api.post('/captcha/new'),
  verifyCaptcha: (captchaId: string, answer: string) => api.post('/captcha/verify', { captchaId, answer })
}

export const emailCodeApi = {
  sendCode: (email: string) => api.post('/user/email/code', { email }),
  verifyCode: (email: string, code: string) => api.post('/user/email/verify', { email, code })
}

export const userApi = {
  register: (userData: any) => api.post('/user/register', userData),
  login: (username: string, password: string, loginType: string, email: string, emailCode: string, twoFactorCode?: string) => {
    const data: Record<string, any> = {}
    if (loginType === 'email_code') {
      data.loginType = 'email_code'
      data.email = email
      data.emailCode = emailCode
    } else {
      data.username = username
      data.password = password
    }
    data.loginIp = safeStorage.getItem('clientIp') || ''
    if (twoFactorCode) data.twoFactorCode = twoFactorCode
    return api.post('/user/login', data)
  },
  forgotPassword: (email: string, code: string, newPassword: string) => api.post('/user/password/forgot', { email, code, newPassword }),
  getLoginLogs: (page: number, size: number) => api.get('/user/login-logs', { params: { page, size } }),
  getUserById: (id: number) => api.get(`/user/${id}`),
  updateUser: (id: number, userData: any) => api.put(`/user/${id}`, userData),
  uploadAvatar: (id: number, formData: FormData) => api.post(`/user/${id}/avatar`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  follow: (userId: number, follow: boolean, sourceManuscriptId?: number) => follow ? api.post(`/follow/${userId}`, sourceManuscriptId ? { source_manuscript_id: sourceManuscriptId } : {}) : api.delete(`/follow/${userId}`),
  checkFollow: (userId: number) => api.get(`/follow/check/${userId}`),
  getFollowingList: (userId: number) => api.get(`/follow/user/${userId}/following`),
  getFollowerList: (userId: number) => api.get(`/follow/user/${userId}/followers`),
  getPinnedVideo: () => api.get('/user/pinned-video'),
  setPinnedVideo: (videoId: number) => api.post(`/user/pinned-video`, { videoId }),
  removePinnedVideo: () => api.delete(`/user/pinned-video`)
}

export const adminLoginLogApi = {
  getLoginLogs: (params: any) => api.get('/admin/login-logs/list', { params }),
  getUserLoginLogs: (userId: number, page: number, size: number) => api.get(`/admin/login-logs/user/${userId}`, { params: { page, size } })
}

export const videoApi = {
  getRecommendedVideos: () => api.get('/manuscript/recommended'),
  getHotVideos: (offset = 0) => api.get(offset ? '/manuscript/hot?offset=' + offset : '/manuscript/hot'),
  getVideoById: (id: number) => api.get(`/manuscript/${id}`),
  getVideoByManuscriptId: (manuscriptId: number, params: any) => api.get(`/manuscript/${manuscriptId}`, { params }),
  getVideosByCategoryId: (id: number) => api.get(`/manuscript/category/${id}`),
  getVideosByUserId: (id: number, sort: string, status: number) => {
    let url = `/manuscript/user/${id}`
    const params = []
    if (sort) params.push(`sort=${sort}`)
    if (status !== undefined) params.push(`status=${status}`)
    if (params.length > 0) url += `?${params.join('&')}`
    return api.get(url)
  },
  searchUserVideos: (userId: number, keyword: string, sort: string) => api.get(`/manuscript/user/${userId}/search?keyword=${encodeURIComponent(keyword)}${sort ? `&sort=${sort}` : ''}`),
  getVideoList: (page: number, size: number) => api.get(`/manuscript/list?page=${page}&size=${size}`),
  uploadVideo: (formData: FormData, onProgress?: (pct: number) => void) => api.post('/manuscript/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    onUploadProgress: onProgress ? (progressEvent: any) => {
      const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total)
      onProgress(percentCompleted)
    } : undefined
  })
}

export const commentApi = {
  getComments: (targetType: string, targetId: number, page = 1, size = 20, sort = 'time') =>
    targetType === 'DYNAMIC'
      ? api.get(`/dynamic/comment/list?dynamicId=${targetId}&page=${page}&size=${size}&sort=${sort}`)
      : api.get(`/comment/list?manuscriptId=${targetId}&page=${page}&size=${size}&sort=${sort}`),

  postComment: (targetType: string, targetId: number, content: string) => {
    const encodedContent = encodeURIComponent(content)
    if (targetType === 'DYNAMIC') {
      return api.post(`/dynamic/comment/add?dynamicId=${targetId}&content=${encodedContent}`, null, {
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
      }).then((res: any) => {
        if (res && res.code === 200 && Array.isArray(res.data)) res.data = res.data[0] || null
        return res
      })
    } else {
      return api.post(`/comment/add`, `manuscriptId=${targetId}&content=${encodedContent}`, {
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
      })
    }
  },

  // ===== 统一评论接口：视频/动态共用一套契约，仅 targetType 分流 =====

  // 回复（顶层评论或楼中楼），动态侧复用 add 接口携带 parentId
  replyTo: (targetType: string, targetId: number, commentId: number, content: string, replyToUserId?: number) => {
    const enc = encodeURIComponent(content)
    if (targetType === 'DYNAMIC') {
      return api.post(`/dynamic/comment/add?dynamicId=${targetId}&content=${enc}&parentId=${commentId}${replyToUserId ? `&replyUserId=${replyToUserId}` : ''}`, null, {
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
      }).then((res: any) => {
        if (res && res.code === 200 && Array.isArray(res.data)) res.data = res.data[0] || null
        return res
      })
    }
    return api.post('/comment/reply', `commentId=${commentId}&content=${enc}${replyToUserId ? `&replyToUserId=${replyToUserId}` : ''}`, {
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
    })
  },

  // 评论/回复点赞与取消（kind 区分顶层评论与回复）
  likeTarget: (targetType: string, kind: 'comment' | 'reply', id: number) => {
    if (targetType === 'DYNAMIC') return api.post(`/dynamic/comment/like/${id}`)
    return kind === 'reply' ? api.post(`/comment/reply/${id}/like`) : api.post(`/comment/${id}/like`)
  },
  unlikeTarget: (targetType: string, kind: 'comment' | 'reply', id: number) => {
    if (targetType === 'DYNAMIC') return api.delete(`/dynamic/comment/like/${id}`)
    return kind === 'reply' ? api.delete(`/comment/reply/${id}/like`) : api.delete(`/comment/${id}/like`)
  },

  // 加载某条评论的回复列表
  getReplies: (targetType: string, commentId: number, page = 1, size = 20) =>
    targetType === 'DYNAMIC'
      ? api.get(`/dynamic/comment/replies?commentId=${commentId}&page=${page}&size=${size}`)
      : api.get(`/comment/${commentId}/replies?page=${page}&size=${size}`),

  replyComment: (commentId: number, content: string, replyToUserId?: number) => api.post('/comment/reply', `commentId=${commentId}&content=${encodeURIComponent(content)}${replyToUserId ? `&replyToUserId=${replyToUserId}` : ''}`, {
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
  }),

  replyDynamicComment: (dynamicId: number, commentId: number, content: string, replyToUserId?: number) => api.post('/dynamic/comment/add', `dynamicId=${dynamicId}&content=${encodeURIComponent(content)}&parentId=${commentId}${replyToUserId ? `&replyUserId=${replyToUserId}` : ''}`, {
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
  }),

  likeComment: (commentId: number) => api.post(`/comment/${commentId}/like`),
  unlikeComment: (commentId: number) => api.delete(`/comment/${commentId}/like`),
  getRepliesByCommentId: (commentId: number, page: number, size: number) => api.get(`/comment/${commentId}/replies?page=${page}&size=${size}`),
  likeReply: (replyId: number) => api.post(`/comment/reply/${replyId}/like`),
  unlikeReply: (replyId: number) => api.delete(`/comment/reply/${replyId}/like`)
}

const requireAuthResult = (data: any) => (
  hasAuthSession()
    ? null
    : Promise.resolve({ code: 401, message: '请先登录', data })
)

export const interactionApi = {
  likeManuscript: (manuscriptId: number, liked: boolean) => liked ? api.post(`/manuscript/${manuscriptId}/like`) : api.delete(`/manuscript/${manuscriptId}/like`),
  coinManuscript: (manuscriptId: number, coinCount: number) => api.post(`/manuscript/${manuscriptId}/coin?coinCount=${coinCount}`),
  collectManuscript: (manuscriptId: number, collected: boolean) => collected ? api.post(`/manuscript/${manuscriptId}/collect`) : api.delete(`/manuscript/${manuscriptId}/collect`),
  shareManuscript: (manuscriptId: number, channel?: string) => api.post(`/manuscript/${manuscriptId}/share`, { channel: channel || 'clipboard' }),
  getShareStatistics: (manuscriptId: number) => api.get(`/manuscript/${manuscriptId}/share/statistics`),
  sendDanmaku: (videoId: number, manuscriptId: number, content: string, time: number, color: string, mode: number) => api.post('/danmaku/send', {
    video_id: videoId, manuscript_id: manuscriptId, content, time, color: color || '#ffffff', mode: mode || 0
  }),
  getDanmakus: (videoId: number) => api.get(`/danmaku/video/${videoId}`),
  getInteractionStatus: (manuscriptId: number) => api.get(`/manuscript/${manuscriptId}/status`),
  getLikedVideos: () => requireAuthResult([]) || api.get('/manuscript/user/likes'),
  getCollectedVideos: () => requireAuthResult([]) || api.get('/manuscript/user/medialist'),
  getFavoriteFolders: () => requireAuthResult([]) || api.get('/manuscript/favorite/folders'),
  createFavoriteFolder: (folderData: any) => api.post('/manuscript/favorite/folders', folderData),
  updateFavoriteFolder: (folderId: number, name: string) => api.put(`/manuscript/favorite/folders/${folderId}`, { name }),
  deleteFavoriteFolder: (folderId: number) => api.delete(`/manuscript/favorite/folders/${folderId}`),
  getFavoriteFolderVideos: (folderId: number, page = 1, size = 12, sortOrder = 'desc') =>
    api.get(`/manuscript/favorite/folders/${folderId}/videos`, { params: { page, size, sortOrder } }),
  addToFavoriteFolders: (manuscriptId: number, folderIds: number[]) => api.post(`/manuscript/${manuscriptId}/favorite`, { folderIds }),
  removeVideoFromFavoriteFolder: (folderId: number, manuscriptId: number) =>
    api.delete(`/manuscript/favorite/folders/${folderId}/videos/${manuscriptId}`),
  getVideoFavoriteFolders: (manuscriptId: number) => api.get(`/manuscript/${manuscriptId}/favorite/folders`),
  updateVideoFavoriteFolders: (manuscriptId: number, folderIds: number[]) => api.put(`/manuscript/${manuscriptId}/favorite/folders`, { folderIds })
}

export const historyApi = {
  getHistoryList: (page = 1, size = 20) => requireAuthResult([]) || api.get('/watch-history', { params: { page, size } }),
  clearHistory: () => api.delete('/watch-history'),
  deleteHistoryItem: (id: number) => api.delete(`/watch-history/${id}`)
}

export const categoryApi = {
  getCategoryList: () => api.get('/category')
}

export const reportApi = {
  submitReport: (data: any) => api.post('/report/submit', {
    target_type: data.targetType,
    target_id: data.targetId,
    manuscript_id: data.manuscriptId,
    reason: data.reason,
    description: data.description
  })
}

export const feedbackApi = {
  // 意见反馈 → 客服工单 POST /api/v1/operation/tickets（后端 source=USER_FEEDBACK）
  submit: (data: { type: string; content: string; contact: string }) =>
    api.post('/operation/tickets', {
      title: data.type,
      content: data.contact
        ? `${data.content}\n\n联系方式：${data.contact}`
        : data.content
    })
}

export const getUserList = (params: Record<string, any>) => api.get('/user/admin/list', { params })
export const getUserById = (id: number) => api.get(`/user/admin/${id}`)
export const updateUserStatus = (id: number, status: string) => api.put(`/user/admin/${id}/status`, { status })
export const resetPassword = (id: number, newPassword: string) => api.put(`/user/admin/${id}/password`, { newPassword })

export default api as {
  (config: any): Promise<any>
  (url: string, config?: any): Promise<any>
  get: (url: string, config?: any) => Promise<any>
  post: (url: string, data?: any, config?: any) => Promise<any>
  put: (url: string, data?: any, config?: any) => Promise<any>
  delete: (url: string, config?: any) => Promise<any>
  request: (config: any) => Promise<any>
  interceptors: typeof api.interceptors
}
