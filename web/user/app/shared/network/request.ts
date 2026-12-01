import axios from 'axios'
import { clearAuthSession } from '~/utils/auth'
import { resetAuthState } from '@/utils/authState'
import { ElMessage } from 'element-plus'
import type { AxiosRequestConfig, AxiosResponse } from 'axios'
import { useAppStore } from '@/stores/app'

/**
 * 旧 teriteri 风格接口统一走 Nuxt 内部代理 /__api_proxy。
 * 不能用 /api：生产 ingress 把 PathPrefix(`/api/`) 直连 core（priority 5），
 * 请求根本到不了 server/api/[...path].ts 的 PATH_MAP，必然 404。
 * /__api_proxy/* 落到默认 web 路由，由 server/routes/__api_proxy/[...path].ts 改写转发。
 */
export const LEGACY_API_BASE_URL = '/__api_proxy'

function getStore() {
  try {
    return useAppStore()
  } catch (e) {
    return null
  }
}

// ===== Go 后端 ManuscriptInfo(扁平) → 前端组件(嵌套) 转换 =====
function snakeToCamel(obj: any): any {
  if (Array.isArray(obj)) return obj.map(snakeToCamel)
  if (obj && typeof obj === 'object') {
    const out: any = {}
    for (const [k, v] of Object.entries(obj)) {
      out[k.replace(/_([a-z])/g, (_, c) => c.toUpperCase())] = snakeToCamel(v)
    }
    return out
  }
  return obj
}

function adaptVideo(v: any) {
  if (!v) return {}
  const video = (v.videos && v.videos[0]) || {}
  let duration: number | string = v.durationSeconds || v.duration || 0
  if (typeof duration === 'string' && duration.includes(':')) {
    const [m, s] = duration.split(':').map(Number)
    duration = m * 60 + (s || 0)
  } else {
    duration = Number(duration) || 0
  }
  return {
    vid: String(v.id),
    bvid: v.bvid || '',
    videoUrl: v.firstVideoPlayUrl || video.playUrlHd || video.playUrl || '',
    coverUrl: v.coverUrl || '',
    title: v.title || '',
    duration,
    uploadDate: v.createdAt || v.uploadTime || '',
    descr: v.description || '',
    good: v.likeCount || 0,
    play: v.viewCount || 0,
    comment: v.commentCount || 0,
    coin: v.coinCount || 0,
    collect: v.collectCount || 0,
    share: v.shareCount || 0,
    danmaku: v.danmakuCount || 0,
    type: v.sourceType || 0,
    top: v.status === 1,
    status: v.reviewStatus ?? v.status ?? 0,
    auth: v.reviewStatus || 0,
    tags: Array.isArray(v.tags) ? v.tags.join('\r\n') : (v.tags || ''),
  }
}

function adaptUser(u: any) {
  if (!u) return { uid: 0 }
  return {
    uid: u.id || 0,
    nickname: u.name || u.nickname || '',
    avatar_url: u.avatar || u.avatar_url || '',
    exp: u.experience || u.level || 0,
    vip: u.vip || 0,
    gender: u.gender || 0,
    fansCount: u.followerCount || u.fansCount || 0,
    followsCount: u.followingCount || u.followsCount || 0,
    loveCount: u.totalLikeCount || u.likedCount || u.loveCount || 0,
    playCount: u.totalViewCount || u.viewCount || u.playCount || 0,
    description: u.bio || u.signature || u.description || '',
    state: u.status || u.state || 0,
    bg_url: u.bgUrl || u.bg_url || '',
    auth: u.auth || 0,
    tags: u.tags || [],
  }
}

function adaptStats(m: any) {
  return {
    play: m.viewCount || 0,
    danmu: m.danmakuCount || 0,
    good: m.likeCount || 0,
    coin: m.coinCount || 0,
    collect: m.collectCount || 0,
    share: m.shareCount || 0,
    comment: m.commentCount || 0,
  }
}

function adaptCard(m: any) {
  return { video: adaptVideo(m), stats: adaptStats(m), user: adaptUser(m.uploader) }
}

function adaptDetail(m: any) {
  const videos = Array.isArray(m.videos)
    ? m.videos.map((v: any) => ({
        vid: String(v.id || ''),
        title: v.title || '',
        playUrl: v.playUrlHd || v.playUrlSd || v.playUrlLd || v.playUrl || '',
        playUrlHd: v.playUrlHd || v.playUrl || '',
        playUrlSd: v.playUrlSd || '',
        playUrlLd: v.playUrlLd || '',
        duration: Number(v.durationSeconds) || 0,
        videoOrder: v.videoOrder || 0,
      }))
    : []
  return {
    video: adaptVideo(m),
    user: adaptUser(m.uploader),
    category: { mcId: m.categoryId || 0, mcName: m.categoryName || '', scId: 0, scName: '' },
    stats: adaptStats(m),
    videos,
    manuscriptId: String(m.id || ''),
  }
}

function isListUrl(url: string) {
  return url.includes('/manuscript/recommended')
    || url.includes('/manuscript/hot')
    || url.includes('/manuscript/list')
    || url.includes('/manuscript/userManuscripts')
    || url.includes('/manuscript/userCollections')
    || url.includes('/manuscript/myLikes')
    || url.includes('/manuscript/category')
    || url.includes('/manuscript/userSearch')
    || url.includes('/video/random/visitor')
    || url.includes('/video/user-works')
    || url.includes('/video/user-love')
    || url.includes('/video/user-collect')
    || url.includes('/video/cumulative/visitor')
    || url.includes('/favorites/')  // 收藏夹内视频列表
}

function isDetailUrl(url: string) {
  return /^\/manuscript\/\d+/.test(url) || /^\/video\/getone/.test(url)
}

// 后端 Conversation(snake_case) → 前端私信 chat item {user, chat, detail, preview}
// 注意：detail.list 刻意留空，历史记录由 MessageList 按 conversation id
// （= chat.id）调 /message/conversations/{id}/messages 分页拉取；
// 若在此预置 last_message 会与第一页重复。左栏预览走 preview 字段。
function adaptChatConversation(c: any): any {
  const uid = c.target_user_id || c.targetUserId || 0
  return {
    user: {
      uid,
      nickname: c.target_user_name || c.targetUserName || '',
      avatar_url: c.target_user_avatar || c.targetUserAvatar || '',
      auth: c.auth || 0,
    },
    chat: {
      unread: c.unread_count || c.unreadCount || 0,
      userId: uid,
      id: c.id || 0,
    },
    detail: {
      more: true,
      list: [],
    },
    preview: c.last_message_content || c.lastMessageContent || '',
  }
}

function adaptResponse(originalUrl: string, data: any) {
  // 私信会话列表(/msg/chat/recent-list) → 后端 Conversation → 前端格式 {user, chat, detail}
  if (String(originalUrl || '').includes('/msg/chat/recent-list')) {
    const raw = Array.isArray(data) ? data : (data && data.list ? data.list : [])
    const list = raw.map(adaptChatConversation)
    return { code: 200, data: { list, more: false }, message: 'ok' }
  }

  // 创建会话(/msg/chat/create/{mid}) → 从会话列表挑出该 mid 的会话，返回单个 chat item
  if (String(originalUrl || '').includes('/msg/chat/create/')) {
    const mid = Number(String(originalUrl).split('/msg/chat/create/').pop())
    const raw = Array.isArray(data) ? data : []
    const found = raw.find((c: any) => (c.target_user_id || c.targetUserId || 0) === mid)
    if (found) {
      return { code: 200, data: adaptChatConversation(found), message: 'ok' }
    }
    // 尚无会话：返回占位 chat item，保证页面挂载不崩（发送消息时会自动建会话）
    return {
      code: 200,
      data: {
        user: { uid: mid, nickname: '', avatar_url: '', auth: 0 },
        chat: { unread: 0, userId: mid, id: 0 },
        detail: { more: true, list: [] },
        preview: '',
      },
      message: 'ok',
    }
  }

  // 空间投稿数(/video/user-works-count) → 直接返回 total 数字
  if (String(originalUrl || '').includes('/video/user-works-count')) {
    return { code: 200, data: (data && data.total) || 0, message: 'ok' }
  }
  // 收藏夹列表(/favorite/get-all/*) → 适配前端格式
  if (String(originalUrl || '').includes('/favorite/get-all')) {
    const list = Array.isArray(data) ? data : []
    const adapted = list.map((f: any) => ({
      fid: f.id,
      title: f.name,
      type: f.name === '默认收藏夹' ? 1 : 0,
      count: f.video_count || 0,
      cover: f.cover || '',
      visible: f.visible ?? 1,
      uid: f.user_id || 0,
    }))
    return { code: 200, data: adapted, message: 'ok' }
  }
  // 空间投稿列表(/video/user-works) → {list: cards, count: total}
  if (String(originalUrl || '').includes('/video/user-works')) {
    const list = Array.isArray(data) ? data : (data && data.list ? data.list : [])
    const cards = list.map((m: any) => adaptCard(snakeToCamel(m)))
    return { code: 200, data: { list: cards, count: (data && data.total) || cards.length }, message: 'ok' }
  }
  // 最近点赞/投币(/video/user-love, /video/user-coins, /video/user-collect) → card 数组
  if (String(originalUrl || '').includes('/video/user-love') || String(originalUrl || '').includes('/video/user-coins') || String(originalUrl || '').includes('/video/user-collect')) {
    const list = Array.isArray(data) ? data : (data && data.list ? data.list : [])
    // /favorites/{id}/videos 返回的已经是前端格式 {info, video, stats, user}，直接透传
    if (list.length > 0 && list[0].info && list[0].video) {
      return { code: 200, data: list, message: 'ok' }
    }
    const cards = list.map((m: any) => adaptCard(snakeToCamel(m)))
    return { code: 200, data: cards, message: 'ok' }
  }
  // 频道列表(/category/getall) → {mcId, mcName, scList}
  // 后端返回扁平分区树(id 用真 B 站 tid, parentId=0 为一级, 否则为二级)
  // HeaderChannel 硬编码 channels[0]=番剧、channels[1]=国创, 故置顶这两个一级分区
  if (String(originalUrl || '').includes('/category/getall')) {
    const flat = Array.isArray(data) ? data : []
    const mains = flat.filter((c: any) => !c.parentId)
    const pinned = [13, 167] // 番剧 / 国创
    mains.sort((a: any, b: any) => {
      const ia = pinned.indexOf(a.id)
      const ib = pinned.indexOf(b.id)
      if (ia !== -1 || ib !== -1) return (ia === -1 ? 99 : ia) - (ib === -1 ? 99 : ib)
      return (a.sortOrder || 0) - (b.sortOrder || 0)
    })
    const channels = mains.map((m: any) => ({
      mcId: m.id,
      mcName: m.name,
      scList: flat
        .filter((c: any) => c.parentId === m.id)
        .sort((a: any, b: any) => (a.sortOrder || 0) - (b.sortOrder || 0))
        .map((s: any) => ({ mcId: m.id, scId: s.id, scName: s.name, descr: '' })),
    }))
    return { code: 200, data: channels, message: 'ok' }
  }

  // 热搜(/search/hot/get) → 保持数组, 后端 {keyword, rank, score} → 前端 {content, type}
  if (String(originalUrl || '').includes('/search/hot')) {
    const raw = Array.isArray(data) ? data : (data || [])
    const adapted = raw
      .filter((c: any) => c && (c.keyword || c.content))
      .map((c: any, idx: number) => ({
        content: c.content || c.keyword || '',
        rank: c.rank || idx + 1,
        score: c.score || 0,
        type: c.type || 0,
      }))
    return { code: 200, data: adapted, message: 'ok' }
  }

  // 搜索视频 → {video, stats, user}
  if (String(originalUrl || '').includes('/search/video') || String(originalUrl || '').includes('/search/videos')) {
    const list = data && data.list ? data.list : []
    const cards = list.map((item: any) => adaptCard(snakeToCamel(item)))
    return { code: 200, data: cards, message: 'ok' }
  }

  // 搜索用户 → {uid, nickname, avatar_url}
  if (String(originalUrl || '').includes('/search/user')) {
    const u = Array.isArray(data) ? data : (data && data.list ? data.list : [])
    const users = u.map((item: any) => {
      const c = snakeToCamel(item)
      return {
        uid: c.id || c.uid || c.mid || 0,
        nickname: c.name || c.nickname || '',
        avatar_url: c.avatar || c.face || '',
        exp: c.level || 0,
        vip: c.vip || 0,
        fansCount: c.followerCount || c.fans || 0,
        auth: c.auth || 0,
        sign: c.signature || c.bio || c.sign || '',
        level: c.level || 0,
        videos: c.videos || 0,
      }
    })
    return { code: 200, data: users, message: 'ok' }
  }

  // 评论列表(/comment/get) → {comments, more}
  if (String(originalUrl || '').includes('/comment/get')) {
    const raw = Array.isArray(data) ? data : []
    const comments = raw.map((c: any) => ({
      id: c.id || 0,
      content: c.content || '',
      createTime: c.createTime || c.createdAt || '',
      love: c.likeCount || 0,
      count: c.replyCount || 0,
      bad: c.dislikeCount || 0,
      liked: !!c.liked,
      user: {
        uid: c.userId ?? c.userUid ?? 0,
        nickname: c.userName || '',
        avatar_url: c.userAvatar || '',
        exp: (c.userLevel || 0) * 50,
        vip: 0,
        auth: 0,
        ...(c.user || {}),
      },
      replies: (c.replies || []).map((r: any) => ({
        id: r.id || 0,
        parentId: r.commentId || 0,
        content: r.content || '',
        createTime: r.createTime || r.createdAt || '',
        love: r.likeCount || 0,
        bad: r.dislikeCount || 0,
        liked: !!r.liked,
        user: {
          uid: r.userId ?? r.userUid ?? 0,
          nickname: r.userName || '',
          avatar_url: r.userAvatar || '',
          exp: (r.userLevel || 0) * 50,
          vip: 0,
          auth: 0,
          ...(r.user || {}),
        },
        toUser: r.replyToUserId || r.replyToUserName ? {
          uid: r.replyToUserId || 0,
          nickname: r.replyToUserName || '',
        } : null,
      })),
    }))
    return { code: 200, data: { comments, more: comments.length >= 20 }, message: 'ok' }
  }

  // 累加推荐(/manuscript/hot cumulative) → {videos, vids, more}
  if (String(originalUrl || '').includes('cumulative') && String(originalUrl || '').includes('visitor')) {
    const cards = Array.isArray(data) ? data.map(adaptCard) : []
    return {
      code: 200,
      data: {
        videos: cards,
        vids: cards.map(c => Number(c.video.vid)),
        more: cards.length > 0,
      },
      message: 'ok',
    }
  }

  // 用户信息(/user/info/get-one) → adaptUser
  if (String(originalUrl || '').includes('/user/info/get-one') || String(originalUrl || '').includes('/user/info')) {
    return { code: 200, data: adaptUser(snakeToCamel(data)), message: 'ok' }
  }

  const isObj = data && typeof data === 'object' && typeof data.id !== 'undefined' && typeof data.coverUrl !== 'undefined'

  if (isDetailUrl(originalUrl) && isObj) {
    return { code: 200, data: adaptDetail(data), message: 'ok' }
  }
  if (isListUrl(originalUrl) && Array.isArray(data)) {
    return { code: 200, data: data.map(adaptCard), message: 'ok' }
  }
  return { code: 200, data, message: 'ok' }
}

function handleAuthFailure(err: any) {
  const store = getStore()
  const is401 = Boolean(err?.response && (err.response.status === 401 || (err.response.headers && err.response.headers.message === 'not login')))
  if (is401) {
    // 登录后各副本必须一起失效：hasAuthSession() 是权威来源，
    // Pinia store（含 persist 的 userStore）只是派生状态。
    clearAllAuthState()
    ElMessage.error('登录已过期，请重新登录')
    if (store) store.isLoading = false
    return
  }
  ElMessage.error('操作失败，请稍后重试')
  if (store) store.isLoading = false
}

/** 401 时同时清可读凭证、cookie 展示信息和所有 Pinia 登录态副本（含持久化）。 */
function clearAllAuthState() {
  if (typeof window === 'undefined') return
  clearAuthSession()
  resetAuthState()
}

export interface RequestConfig extends AxiosRequestConfig {
  headers?: any
}

export function get<T = any>(url: string, config?: RequestConfig): Promise<AxiosResponse<T>> {
  const instance = axios.create({
    baseURL: LEGACY_API_BASE_URL,
    timeout: 30000,
    withCredentials: true
  })

  instance.interceptors.response.use(
    (origResponse) => {
      if (origResponse.data && origResponse.data.code !== undefined && origResponse.data.code !== 200) {
        ElMessage.error(origResponse.data.message || '未知错误, 请打开控制台查看')
        return origResponse
      }
      const adapted = adaptResponse(url, origResponse.data && origResponse.data.data)
      return { ...origResponse, data: adapted }
    },
    (err) => {
      // 未登录(401)：与 client.ts 一致，仅读接口优雅降级为空数据，避免 Uncaught (in promise)
      const isRead = (err.config && err.config.method || 'get').toLowerCase() === 'get'
      if (err.response && err.response.status === 401 && isRead) {
        // 读接口优雅降级为空数据，但会话状态仍要清，否则刷新后出现"已登录"幻觉
        clearAllAuthState()
        return Promise.resolve({ ...err.response, data: { code: 401, data: [], message: '请先登录' } })
      }
      console.error(err)
      handleAuthFailure(err)
      return Promise.reject(err)
    }
  )

  instance.defaults.withCredentials = true

  if (config) {
    if (config.params) {
      if (config.headers) {
        return instance.get(url, { params: config.params, headers: config.headers })
      }
      return instance.get(url, { params: config.params })
    }
    if (config.headers) {
      return instance.get(url, { headers: config.headers })
    }
  }
  return instance.get(url)
}

export function post<T = any>(url: string, data?: any, headers?: any): Promise<AxiosResponse<T>> {
  const instance = axios.create({
    baseURL: LEGACY_API_BASE_URL,
    timeout: 30000,
    withCredentials: true
  })

  instance.interceptors.response.use(
    (origResponse) => {
      if (origResponse.data && origResponse.data.code !== undefined && origResponse.data.code !== 200) {
        ElMessage.error(origResponse.data.message || '未知错误, 请打开控制台查看')
      }
      return origResponse
    },
    (err) => {
      console.error(err)
      handleAuthFailure(err)
      return Promise.reject(err)
    }
  )

  instance.defaults.withCredentials = true

  if (headers) return instance.post(url, data, headers)
  return instance.post(url, data)
}

export function del<T = any>(url: string, config?: RequestConfig): Promise<AxiosResponse<T>> {
  const instance = axios.create({
    baseURL: LEGACY_API_BASE_URL,
    timeout: 30000,
    withCredentials: true
  })

  instance.interceptors.response.use(
    (origResponse) => {
      if (origResponse.data && origResponse.data.code !== undefined && origResponse.data.code !== 200) {
        ElMessage.error(origResponse.data.message || '未知错误, 请打开控制台查看')
      }
      return origResponse
    },
    (err) => {
      console.error(err)
      handleAuthFailure(err)
      return Promise.reject(err)
    }
  )

  instance.defaults.withCredentials = true

  if (config && config.params) return instance.delete(url, { params: config.params })
  return instance.delete(url)
}

export function put<T = any>(url: string, data?: any, headers?: any): Promise<AxiosResponse<T>> {
  const instance = axios.create({
    baseURL: LEGACY_API_BASE_URL,
    timeout: 30000,
    withCredentials: true
  })

  instance.interceptors.response.use(
    (origResponse) => {
      if (origResponse.data && origResponse.data.code !== undefined && origResponse.data.code !== 200) {
        ElMessage.error(origResponse.data.message || '未知错误, 请打开控制台查看')
      }
      return origResponse
    },
    (err) => {
      console.error(err)
      handleAuthFailure(err)
      return Promise.reject(err)
    }
  )

  instance.defaults.withCredentials = true

  if (headers) return instance.put(url, data, headers)
  return instance.put(url, data)
}

// 通用请求（支持任意 method，如 DELETE /manuscript/{id}/like）
// 与 post/del 相同的错误处理，但把响应 body 原样返回（不包一层 adapt）
export function request<T = any>(config: RequestConfig & { method?: string; data?: any }): Promise<AxiosResponse<T>> {
  const instance = axios.create({
    baseURL: LEGACY_API_BASE_URL,
    timeout: 30000,
    withCredentials: true
  })

  instance.interceptors.response.use(
    (origResponse) => {
      if (origResponse.data && origResponse.data.code !== undefined && origResponse.data.code !== 200) {
        ElMessage.error(origResponse.data.message || '未知错误, 请打开控制台查看')
      }
      return origResponse
    },
    (err) => {
      console.error(err)
      handleAuthFailure(err)
      return Promise.reject(err)
    }
  )

  return instance.request(config)
}

export { adaptVideo, adaptUser, adaptStats, adaptCard, adaptDetail, adaptResponse, isListUrl, isDetailUrl, snakeToCamel }