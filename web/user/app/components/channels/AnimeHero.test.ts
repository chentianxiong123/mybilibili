import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AnimeHero from './AnimeHero.vue'

const banners = [
  { id: '1', title: '本站推荐一', imageUrl: '/one.jpg', href: '/anime/index?style=原创' },
  { id: '2', title: '本站推荐二', imageUrl: '/two.jpg', href: '/video/BVLOCAL' },
]

describe('AnimeHero', () => {
  it('缩略图是可操作按钮，选择与键盘方向键更新选中项', async () => {
    const wrapper = mount(AnimeHero, { props: { banners, selectedIndex: 0, loading: false, error: '' } })
    const thumbs = wrapper.findAll('button.hero-thumbnail')
    expect(thumbs[0].attributes('aria-pressed')).toBe('true')
    await thumbs[1].trigger('click')
    expect(wrapper.emitted('select')?.[0]).toEqual([1])
    await wrapper.setProps({ selectedIndex: 1 })
    expect(wrapper.get('h1').text()).toBe('本站推荐二')
    expect(wrapper.get('a.hero-open').attributes('href')).toBe('/video/BVLOCAL')
    expect(wrapper.get('.hero-image').attributes('src')).toBe('/two.jpg')
    await wrapper.get('.hero-thumbnails').trigger('keydown', { key: 'ArrowRight' })
    expect(wrapper.emitted('select')?.[1]).toEqual([0])
  })

  it('无横幅时保留七格视觉结构，加载时不创建虚假轮播控件', () => {
    const wrapper = mount(AnimeHero, { props: { banners: [], selectedIndex: 0, loading: true, error: '' } })
    expect(wrapper.findAll('.hero-thumbnail.placeholder')).toHaveLength(7)
    expect(wrapper.findAll('button.hero-thumbnail')).toHaveLength(0)
    expect(wrapper.get('[role="status"]').text()).toContain('正在加载')
    expect(wrapper.get('section').attributes('aria-busy')).toBe('true')
  })

  it('失败可重试，损坏图片移除后仍保留本地入口', async () => {
    const wrapper = mount(AnimeHero, { props: { banners: [], selectedIndex: 0, loading: false, error: '推荐横幅加载失败' } })
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
    await wrapper.setProps({ banners, error: '' })
    await wrapper.get('.hero-image').trigger('error')
    expect(wrapper.find('.hero-image').exists()).toBe(false)
    expect(wrapper.findAll('button.hero-thumbnail')).toHaveLength(2)
    expect(wrapper.get('a.hero-open').attributes('href')).toBe('/anime/index?style=原创')
    await wrapper.setProps({ loading: true })
    expect(wrapper.find('.hero-image').exists()).toBe(true)
  })

  it('已加载横幅在刷新失败时保留内容并显示重试入口', async () => {
    const wrapper = mount(AnimeHero, { props: { banners, selectedIndex: 0, loading: false, error: '推荐横幅刷新失败' } })
    expect(wrapper.get('h1').text()).toBe('本站推荐一')
    expect(wrapper.get('[role="alert"]').text()).toContain('刷新失败')
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })
})
