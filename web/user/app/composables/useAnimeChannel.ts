import { computed, ref } from 'vue'
import { categoryApi, videoApi } from '@/api/client'
import { getCategoryBanners, getHomeBanners } from '@/api/banner'
import { normalizeVideoCard } from '@/utils/videoCard'

export interface AnimeVideo {
  id: string | number
  manuscriptId: string | number
  bvid?: string
  href: string
  title: string
  coverUrl: string
  subtitle: string
  description: string
  viewCount: number
  publishedAt: number
  manuscript: Record<string, any>
}

export interface AnimeBanner {
  id: string
  title: string
  imageUrl: string
  href: string
}

interface Category {
  id: number
  name?: string
  parentId?: number
  children?: Category[]
}

const BILIBILI_HOST = /(^|\.)(bilibili\.com|bilibili\.tv|hdslb\.com|b23\.tv|biliimg\.com|acgvideo\.com)$/i

/** API-provided media is used as-is, excluding upstream Bilibili assets. */
export function animeImageUrl(value: unknown): string {
  if (typeof value !== 'string' || !value.trim()) return ''
  const input = value.trim()
  if (input.includes('\\')) return ''
  if (input.startsWith('/') && !input.startsWith('//')) return input
  try {
    const url = new URL(input.startsWith('//') ? `https:${input}` : input)
    return /^https?:$/.test(url.protocol) && !BILIBILI_HOST.test(url.hostname) ? url.href : ''
  } catch {
    return ''
  }
}

/** Banner clicks stay within this site, including same-origin absolute URLs. */
export function animeLocalHref(value: unknown): string {
  if (typeof value !== 'string' || !value.trim()) return '/anime/index'
  const input = value.trim()
  if (input.startsWith('/') && !input.startsWith('//') && !input.includes('\\')) return input
  if (typeof window !== 'undefined') {
    try {
      const url = new URL(input, window.location.origin)
      if (url.origin === window.location.origin && /^https?:$/.test(url.protocol)) {
        return `${url.pathname}${url.search}${url.hash}`
      }
    } catch {
      // Invalid or external links fall back to the local anime index.
    }
  }
  return '/anime/index'
}

export function animeResponseList(response: any): any[] {
  if (response?.code !== undefined && Number(response.code) !== 200 && Number(response.code) !== 0) {
    throw new Error('番剧数据请求失败')
  }
  if (Array.isArray(response)) return response
  if (Array.isArray(response?.data?.list)) return response.data.list
  if (Array.isArray(response?.data)) return response.data
  if (Array.isArray(response?.list)) return response.list
  throw new Error('番剧数据格式异常')
}

function flattenCategories(list: Category[], parentId?: number): Category[] {
  return list.flatMap(category => [
    { ...category, parentId: category.parentId ?? parentId },
    ...flattenCategories(Array.isArray(category.children) ? category.children : [], Number(category.id)),
  ])
}

function animeCategoryIds(list: Category[], rootId: number): Set<number> {
  const ids = new Set([rootId])
  let added = true
  while (added) {
    added = false
    for (const category of list) {
      if (ids.has(Number(category.parentId)) && !ids.has(Number(category.id))) {
        ids.add(Number(category.id))
        added = true
      }
    }
  }
  return ids
}

function animePublishedAt(value: any): number {
  if (value instanceof Date) return value.getTime()
  if (typeof value === 'number') return value
  if (typeof value === 'string') {
    return /^\d+$/.test(value.trim()) ? Number(value) : new Date(value.replace(' ', 'T')).getTime()
  }
  if (Array.isArray(value)) {
    const [year, month = 1, day = 1, hour = 0, minute = 0, second = 0] = value
    return new Date(year, month - 1, day, hour, minute, second).getTime()
  }
  if (value && typeof value === 'object') return animePublishedAt(value.date ?? value.time ?? value.timestamp)
  return 0
}

export function normalizeAnimeVideos(items: any[], allowedCategoryIds = new Set([13])): AnimeVideo[] {
  const seen = new Set<string>()
  return items.flatMap(item => {
    if (!item || /^(bilibili|bili)$/i.test(String(item.sourceType || item.source_type || ''))) return []
    const categoryId = item.categoryId ?? item.category_id ?? item.category?.id
    if (categoryId != null && !allowedCategoryIds.has(Number(categoryId))) return []
    const card = normalizeVideoCard(item)
    if (!card) return []
    const key = String(card.manuscriptId)
    if (seen.has(key)) return []
    seen.add(key)
    const firstVideo = Array.isArray(item.videos) ? item.videos[0] : undefined
    // normalizeVideoCard currently omits bvid, so preserve the original identity here.
    const bvid = item.bvid || firstVideo?.bvid
    const videoId = bvid || item.firstVideoId || item.videoId || firstVideo?.id || firstVideo?.vid
    const href = videoId
      ? `/video/${encodeURIComponent(String(videoId))}`
      : `/video/${encodeURIComponent(key)}`
    const rawCount = item.viewCount ?? item.view_count ?? item.play
    const viewCount = Number.isFinite(Number(rawCount)) ? Math.max(0, Number(rawCount)) : 0
    const author = item.uploader?.name || item.userName || item.user_name || item.username || item.nickname || item.author
    const subtitle = [author, card.dateText ? `${card.dateText} 更新` : ''].filter(Boolean).join(' · ')
    const publishedAt = animePublishedAt(card.uploadTime)
    return [{
      id: card.id,
      manuscriptId: card.manuscriptId,
      bvid: bvid ? String(bvid) : undefined,
      href,
      title: String(card.title || '未命名番剧稿件'),
      coverUrl: animeImageUrl(card.coverUrl),
      subtitle,
      description: String(item.description || item.desc || item.introduction || ''),
      viewCount,
      publishedAt: Number.isFinite(publishedAt) ? publishedAt : 0,
      manuscript: item,
    }]
  })
}

export function normalizeAnimeBanners(items: any[]): AnimeBanner[] {
  const seen = new Set<string>()
  return items.flatMap((item, index) => {
    const imageUrl = animeImageUrl(item?.imageUrl)
    if (!imageUrl || seen.has(imageUrl)) return []
    seen.add(imageUrl)
    return [{
      id: String(item.id ?? index),
      title: String(item.title || '番剧频道推荐'),
      imageUrl,
      href: animeLocalHref(item.linkUrl),
    }]
  }).slice(0, 7)
}

export function animeIndexYears(currentYear = new Date().getFullYear() + 1): number[] {
  return Array.from({ length: 8 }, (_, index) => currentYear - index)
}

export function useAnimeChannel() {
  const videos = ref<AnimeVideo[]>([])
  const banners = ref<AnimeBanner[]>([])
  const categoryId = ref(13)
  const loading = ref(true)
  const bannersLoading = ref(true)
  const error = ref('')
  const bannerError = ref('')
  const selectedBannerIndex = ref(0)
  const selectedFeatureIndex = ref(0)
  let pending: Promise<void> | undefined

  const rankedVideos = computed(() => [...videos.value].sort((left, right) => right.viewCount - left.viewCount))
  const recentVideos = computed(() => [...videos.value].sort((left, right) => right.publishedAt - left.publishedAt))
  const selectedBanner = computed(() => banners.value[selectedBannerIndex.value] || null)
  const featuredVideos = computed(() => recentVideos.value.slice(0, 4))
  const selectedFeature = computed(() => featuredVideos.value[selectedFeatureIndex.value] || null)

  function selectBanner(index: number) {
    if (Number.isInteger(index) && index >= 0 && index < banners.value.length) selectedBannerIndex.value = index
  }

  function selectFeature(index: number) {
    if (Number.isInteger(index) && index >= 0 && index < featuredVideos.value.length) selectedFeatureIndex.value = index
  }

  async function fetchBanners(id: number) {
    bannersLoading.value = true
    bannerError.value = ''
    try {
      let categoryBanners: AnimeBanner[] = []
      try {
        categoryBanners = normalizeAnimeBanners(animeResponseList(await getCategoryBanners(id)))
      } catch {
        // The site's homepage banners are the only fallback, never unrelated videos.
      }
      banners.value = categoryBanners.length
        ? categoryBanners
        : normalizeAnimeBanners(animeResponseList(await getHomeBanners()))
      selectedBannerIndex.value = 0
    } catch {
      bannerError.value = '推荐横幅加载失败，请重试'
    } finally {
      bannersLoading.value = false
    }
  }

  async function fetchVideos(id: number, allowedIds: Set<number>) {
    loading.value = true
    error.value = ''
    try {
      videos.value = normalizeAnimeVideos(animeResponseList(await videoApi.getVideosByCategoryId(id)), allowedIds)
      selectedFeatureIndex.value = 0
    } catch {
      error.value = '番剧内容加载失败，请稍后重试'
    } finally {
      loading.value = false
    }
  }

  function load(): Promise<void> {
    if (pending) return pending
    loading.value = true
    bannersLoading.value = true
    error.value = ''
    bannerError.value = ''
    pending = (async () => {
      let categories: Category[] = []
      try {
        categories = flattenCategories(animeResponseList(await categoryApi.getCategoryList()))
      } catch {
        // The existing site contract reserves category 13 for anime.
      }
      const animeCategory = categories.find(category => category.name === '番剧')
      categoryId.value = Number(animeCategory?.id) || 13
      await Promise.all([
        fetchVideos(categoryId.value, animeCategoryIds(categories, categoryId.value)),
        fetchBanners(categoryId.value),
      ])
    })().finally(() => { pending = undefined })
    return pending
  }

  return {
    videos, banners, categoryId, loading, bannersLoading, error, bannerError,
    selectedBannerIndex, selectedBanner, rankedVideos, recentVideos,
    featuredVideos, selectedFeatureIndex, selectedFeature,
    selectBanner, selectFeature, load, reload: load,
  }
}
