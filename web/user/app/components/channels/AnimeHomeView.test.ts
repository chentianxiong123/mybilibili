import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const mocks = vi.hoisted(() => ({ categories: vi.fn(), videos: vi.fn(), categoryBanners: vi.fn(), homeBanners: vi.fn() }))
vi.mock('@/api/client', () => ({ categoryApi: { getCategoryList: mocks.categories }, videoApi: { getVideosByCategoryId: mocks.videos } }))
vi.mock('@/api/banner', () => ({ getCategoryBanners: mocks.categoryBanners, getHomeBanners: mocks.homeBanners }))
vi.mock('@/components/site/headerBar/HeaderBar.vue', () => ({
  default: { props: ['fullNavigation'], template: '<header class="header-stub" :data-full-navigation="fullNavigation" />' },
}))
import AnimeHomeView from '@/views/web/AnimeHomeView.vue'

beforeEach(() => {
  vi.resetAllMocks()
  mocks.categories.mockResolvedValue({ data: [{ id: 13, name: '番剧' }, { id: 167, name: '国创' }] })
  mocks.videos.mockResolvedValue({ code: 200, data: [] })
  mocks.categoryBanners.mockResolvedValue({ code: 200, data: [] })
  mocks.homeBanners.mockResolvedValue({ code: 200, data: [] })
})
afterEach(() => { vi.useRealTimers() })

describe('AnimeHomeView 首页组合', () => {
  it('空数据仍呈现完整首页壳、真实索引链接与动态预告年份', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-06-01T12:00:00Z'))
    const wrapper = mount(AnimeHomeView, { global: { stubs: { ChannelFooter: true } } })
    await flushPromises()
    expect(wrapper.get('.header-stub').attributes('data-full-navigation')).toBe('true')
    expect(wrapper.findAll('.anime-index .index-card')).toHaveLength(3)
    expect(wrapper.findAll('.anime-section-header h2').map(node => node.text())).toEqual(['番剧热播榜', '新热推荐', '猜你喜欢'])
    expect(wrapper.findAll('.poster-placeholder')).toHaveLength(12)
    expect(wrapper.findAll('.hero-thumbnail.placeholder')).toHaveLength(7)
    expect(wrapper.findAll('.index-links a').every(link => link.attributes('href').startsWith('/anime/index?'))).toBe(true)
    const yearGroups = wrapper.findAll('.year-links .index-link-group')
    expect(yearGroups.map(group => group.findAll('a').map(link => link.text()))).toEqual([
      ['2031', '2027'], ['2030', '2026'], ['2029', '2025'], ['2028', '2024'],
    ])
    expect(wrapper.text()).toContain('新故事即将上线')
    expect(wrapper.text()).not.toMatch(/页面内容待建设|路由对齐|大会员|评分\d|更新至\d/)
    wrapper.unmount()
  })

  it('请求失败后通过页面按钮重试恢复，并支持新热推荐切换', async () => {
    mocks.videos.mockRejectedValueOnce(new Error('network'))
    const wrapper = mount(AnimeHomeView, { global: { stubs: { ChannelFooter: true } } })
    await flushPromises()
    expect(wrapper.findAll('[role="alert"]').length).toBeGreaterThan(0)
    mocks.videos.mockResolvedValue({ code: 200, data: [
      { id: 1, bvid: 'BVFIRST', title: '第一部本站番剧', description: '真实简介一', coverUrl: '/one.jpg', viewCount: 10 },
      { id: 2, videos: [{ bvid: 'BVSECOND', id: 20 }], title: '第二部本站番剧', description: '真实简介二', coverUrl: '/two.jpg', viewCount: 100 },
    ] })
    await wrapper.get('.section-error button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.get('.ranked-grid .poster-title').text()).toBe('第二部本站番剧')
    expect(wrapper.get('.ranked-grid .poster-cover').attributes('href')).toBe('/video/BVSECOND')
    await wrapper.findAll('.feature-choices button')[1].trigger('click')
    expect(wrapper.get('.feature-title').text()).toBe('第二部本站番剧')
    expect(wrapper.get('.feature-description').text()).toBe('真实简介二')
    expect(wrapper.get('.feature-watch').attributes('href')).toBe('/video/BVSECOND')
    expect(mocks.videos.mock.calls.every(([id]) => id === 13)).toBe(true)
    wrapper.unmount()
  })
})
