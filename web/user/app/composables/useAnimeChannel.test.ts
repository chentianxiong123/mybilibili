import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  categories: vi.fn(), videos: vi.fn(), categoryBanners: vi.fn(), homeBanners: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  categoryApi: { getCategoryList: mocks.categories },
  videoApi: { getVideosByCategoryId: mocks.videos },
}))
vi.mock('@/api/banner', () => ({ getCategoryBanners: mocks.categoryBanners, getHomeBanners: mocks.homeBanners }))

import {
  animeImageUrl, animeIndexYears, animeLocalHref, animeResponseList,
  normalizeAnimeBanners, normalizeAnimeVideos, useAnimeChannel,
} from './useAnimeChannel'

beforeEach(() => {
  vi.resetAllMocks()
  mocks.categories.mockResolvedValue({ code: 200, data: [
    { id: 1, name: '动画' }, { id: 13, name: '番剧' }, { id: 167, name: '国创' },
    { id: 33, name: '番剧子分类', parentId: 13 },
  ] })
  mocks.videos.mockResolvedValue({ code: 200, data: { list: [] } })
  mocks.categoryBanners.mockResolvedValue({ code: 200, data: [] })
  mocks.homeBanners.mockResolvedValue({ code: 200, data: [] })
})
afterEach(() => { vi.useRealTimers() })

describe('番剧数据适配', () => {
  it('兼容分类与稿件接口的数组/list结构，失败码和畸形数据进入错误态', () => {
    for (const response of [[1], { data: [1] }, { data: { list: [1] } }, { list: [1] }]) {
      expect(animeResponseList(response)).toEqual([1])
    }
    expect(() => animeResponseList({ code: 500, data: [] })).toThrow()
    expect(() => animeResponseList({ code: 200, data: null })).toThrow()
  })

  it('去重且保留本站bvid优先级，数值视频ID与稿件ID逐级回退', () => {
    const result = normalizeAnimeVideos([
      { id: 1, title: '本站原创', bvid: 'BVLOCAL1', videos: [{ id: 9, bvid: 'BVOTHER' }], cover: '/covers/1.jpg' },
      { id: '1', title: '重复稿件' },
      { id: 2, title: '分P稿件', videos: [{ id: 20, bvid: 'BVLOCAL2' }] },
      { id: 3, title: '数字视频', firstVideoId: 30 },
      { id: 4, title: '仅有稿件' },
    ])
    expect(result.map(video => video.href)).toEqual(['/video/BVLOCAL1', '/video/BVLOCAL2', '/video/30', '/video/4'])
    expect(result[0].coverUrl).toBe('/covers/1.jpg')
    expect(result[0].manuscript.title).toBe('本站原创')
    expect(result[0]).not.toHaveProperty('score')
    expect(result[0]).not.toHaveProperty('episodes')
  })

  it('本地日期数组、数值时间戳和日期对象保留真实发布时间', () => {
    const timestamp = new Date(2026, 11, 1, 12, 30).getTime()
    const result = normalizeAnimeVideos([
      { id: 1, createdAt: [2026, 12, 1, 12, 30] },
      { id: 2, createdAt: String(timestamp) },
      { id: 3, createdAt: new Date(timestamp) },
    ])
    expect(result.map(video => video.publishedAt)).toEqual([timestamp, timestamp, timestamp])
  })

  it('排除其他分区与外站导入稿件，保留番剧子分类', () => {
    const result = normalizeAnimeVideos([
      { id: 1, categoryId: 13 }, { id: 2, category_id: 33 },
      { id: 3, categoryId: 167 }, { id: 4, categoryId: 1 },
      { id: 5, sourceType: 'bilibili' }, null, { title: '无身份数据' },
    ], new Set([13, 33]))
    expect(result.map(video => video.manuscriptId)).toEqual([1, 2])
  })

  it('只使用有效本站API媒体且不加载B站资源，横幅链接保持站内', () => {
    expect(animeImageUrl('https://i0.hdslb.com/test.jpg')).toBe('')
    expect(animeImageUrl('https://www.bilibili.com/logo.png')).toBe('')
    expect(animeImageUrl('javascript:alert(1)')).toBe('')
    expect(animeImageUrl('/covers/local.webp')).toBe('/covers/local.webp')
    const result = normalizeAnimeBanners([
      { id: 1, imageUrl: '/local.jpg', title: '本期横幅', linkUrl: '/anime/index?year=2026' },
      { id: 2, imageUrl: '/local.jpg' },
      { id: 3, imageUrl: 'https://i0.hdslb.com/other.jpg' },
      { id: 4, imageUrl: '/second.jpg', linkUrl: 'https://www.bilibili.com/anime/' },
    ])
    expect(result).toHaveLength(2)
    expect(result[0].href).toBe('/anime/index?year=2026')
    expect(result[1].href).toBe('/anime/index')
    expect(animeLocalHref('//example.com')).toBe('/anime/index')
    expect(animeLocalHref('/\\example.com')).toBe('/anime/index')
  })

  it('预告年份随运行年份变化，并保留连续八年', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2032-06-01T12:00:00Z'))
    expect(animeIndexYears()).toEqual([2033, 2032, 2031, 2030, 2029, 2028, 2027, 2026])
    expect(animeIndexYears(2040)).toEqual([2040, 2039, 2038, 2037, 2036, 2035, 2034, 2033])
  })
})

describe('useAnimeChannel 请求与交互', () => {
  it('只请求番剧分类，热播与更新时间使用真实字段排序且不改原列表', async () => {
    mocks.videos.mockResolvedValue({ code: 200, data: { list: [
      { id: 1, title: '第一项', categoryId: 13, play: 20, createdAt: '2026-01-01 12:00:00' },
      { id: 2, title: '第二项', categoryId: 33, viewCount: 200, createdAt: '2026-02-01 12:00:00' },
      { id: 3, title: '第三项', categoryId: 13, viewCount: 50, createdAt: '2026-03-01 12:00:00' },
      { id: 4, categoryId: 167 },
    ] } })
    const state = useAnimeChannel()
    await state.load()
    expect(mocks.videos).toHaveBeenCalledExactlyOnceWith(13)
    expect(state.videos.value.map(video => video.manuscriptId)).toEqual([1, 2, 3])
    expect(state.rankedVideos.value.map(video => video.manuscriptId)).toEqual([2, 3, 1])
    expect(state.recentVideos.value.map(video => video.manuscriptId)).toEqual([3, 2, 1])
    expect(state.error.value).toBe('')
    expect(state.loading.value).toBe(false)
  })

  it('兼容分类树并发现真实番剧ID，不回退国创或动画', async () => {
    mocks.categories.mockResolvedValue([{ id: 90, name: '番剧', children: [{ id: 91, name: '子类' }] }])
    mocks.videos.mockResolvedValue({ data: [{ id: 1, categoryId: 91 }, { id: 2, categoryId: 1 }] })
    const state = useAnimeChannel()
    await state.load()
    expect(mocks.videos).toHaveBeenCalledWith(90)
    expect(state.videos.value.map(video => video.manuscriptId)).toEqual([1])
  })

  it('分类列表不可用仍使用本站既有番剧13契约', async () => {
    mocks.categories.mockRejectedValue(new Error('network'))
    const state = useAnimeChannel()
    await state.load()
    expect(mocks.videos).toHaveBeenCalledExactlyOnceWith(13)
    expect(state.error.value).toBe('')
  })

  it('空分类横幅回退本站首页横幅，有分类横幅则不用后备', async () => {
    mocks.homeBanners.mockResolvedValue({ code: 200, data: [{ id: 1, title: '本站活动', imageUrl: '/home.jpg' }] })
    const state = useAnimeChannel()
    await state.load()
    expect(state.banners.value[0]?.imageUrl).toBe('/home.jpg')
    expect(mocks.homeBanners).toHaveBeenCalledTimes(1)
    mocks.categoryBanners.mockResolvedValue({ code: 200, data: [{ id: 2, imageUrl: '/anime.jpg' }] })
    await state.reload()
    expect(state.banners.value[0]?.imageUrl).toBe('/anime.jpg')
    expect(mocks.homeBanners).toHaveBeenCalledTimes(1)
  })

  it('横幅失败与视频失败独立呈现，重试能恢复，不伪装为空列表', async () => {
    mocks.videos.mockResolvedValueOnce({ code: 503, data: [] })
    mocks.categoryBanners.mockRejectedValueOnce(new Error('banner'))
    mocks.homeBanners.mockRejectedValueOnce(new Error('fallback'))
    const state = useAnimeChannel()
    await state.load()
    expect(state.error.value).toContain('加载失败')
    expect(state.bannerError.value).toContain('加载失败')
    expect(state.loading.value).toBe(false)
    expect(state.bannersLoading.value).toBe(false)
    mocks.videos.mockResolvedValue({ code: 200, data: [{ id: 1, bvid: 'BVRECOVERED' }] })
    await state.reload()
    expect(state.error.value).toBe('')
    expect(state.bannerError.value).toBe('')
    expect(state.videos.value[0]?.href).toBe('/video/BVRECOVERED')
  })

  it('进行中的重试复用请求，加载状态在完成后解除', async () => {
    let resolve!: (value: unknown) => void
    mocks.videos.mockImplementationOnce(() => new Promise(done => { resolve = done }))
    const state = useAnimeChannel()
    const first = state.load()
    const second = state.reload()
    expect(first).toBe(second)
    await Promise.resolve()
    expect(state.loading.value).toBe(true)
    resolve({ code: 200, data: [] })
    await first
    expect(mocks.categories).toHaveBeenCalledTimes(1)
    expect(mocks.videos).toHaveBeenCalledTimes(1)
    expect(state.loading.value).toBe(false)
  })

  it('缩略图与新热推荐选择只接受有效索引', async () => {
    mocks.videos.mockResolvedValue({ data: [{ id: 1 }, { id: 2 }] })
    mocks.categoryBanners.mockResolvedValue({ data: [{ id: 1, imageUrl: '/1.jpg' }, { id: 2, imageUrl: '/2.jpg' }] })
    const state = useAnimeChannel()
    await state.load()
    state.selectBanner(1)
    state.selectFeature(1)
    expect(state.selectedBanner.value?.imageUrl).toBe('/2.jpg')
    expect(state.selectedFeature.value?.manuscriptId).toBe(2)
    for (const value of [-1, 9, 0.5, NaN]) { state.selectBanner(value); state.selectFeature(value) }
    expect(state.selectedBannerIndex.value).toBe(1)
    expect(state.selectedFeatureIndex.value).toBe(1)
  })
})
