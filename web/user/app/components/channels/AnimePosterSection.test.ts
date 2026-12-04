import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AnimePosterSection from './AnimePosterSection.vue'
import type { AnimeVideo } from '@/composables/useAnimeChannel'

const video: AnimeVideo = {
  id: 1, manuscriptId: 1, bvid: 'BVLOCAL', href: '/video/BVLOCAL', title: '本站原创番剧',
  coverUrl: '/covers/one.jpg', subtitle: '本站作者 · 12-01 更新', description: '', viewCount: 15, publishedAt: 0, manuscript: {},
}

describe('AnimePosterSection', () => {
  it('标题和封面都指向本地视频，只渲染已有文案，不虚构集数评分', () => {
    const wrapper = mount(AnimePosterSection, { props: { title: '番剧热播榜', ranked: true, videos: [video], loading: false, error: '' } })
    expect(wrapper.get('.poster-cover').attributes('href')).toBe('/video/BVLOCAL')
    expect(wrapper.get('.poster-title').attributes('href')).toBe('/video/BVLOCAL')
    expect(wrapper.get('.poster-subtitle').text()).toBe('本站作者 · 12-01 更新')
    expect(wrapper.get('.poster-rank').text()).toBe('1')
    expect(wrapper.text()).not.toMatch(/评分|大会员|全\d+集|更新至/)
  })

  it('空态和加载态保留六格封面布局，刷新按钮发出重试', async () => {
    const wrapper = mount(AnimePosterSection, { props: { title: '猜你喜欢', videos: [], loading: true, error: '' } })
    expect(wrapper.findAll('.poster-placeholder')).toHaveLength(6)
    expect(wrapper.findAll('a.poster-cover')).toHaveLength(0)
    expect(wrapper.text()).toContain('正在加载')
    await wrapper.setProps({ loading: false })
    expect(wrapper.get('.section-empty').text()).toContain('暂时还没有番剧')
    await wrapper.get('.section-empty button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })

  it('网络错误与空态区分，重试与封面加载失败都可恢复正常入口', async () => {
    const wrapper = mount(AnimePosterSection, { props: { title: '番剧热播榜', videos: [], loading: false, error: '番剧内容加载失败' } })
    expect(wrapper.get('[role="alert"]').text()).toContain('加载失败')
    expect(wrapper.find('.section-empty').exists()).toBe(false)
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
    await wrapper.setProps({ videos: [{ ...video, subtitle: '' }], error: '' })
    await wrapper.get('.poster-cover img').trigger('error')
    expect(wrapper.get('.cover-unavailable').text()).toBe('暂无封面')
    expect(wrapper.get('a.poster-cover').attributes('href')).toBe('/video/BVLOCAL')
    expect(wrapper.find('.poster-subtitle').exists()).toBe(false)
  })
})
