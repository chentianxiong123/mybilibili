import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import AnimeTimelineView from '@/views/web/AnimeTimelineView.vue'
const model = { videos: ref<any[]>([]), loading: ref(false), error: ref(''), load: vi.fn() }
vi.mock('@/composables/useAnimeChannel', () => ({ useAnimeChannel: () => model }))
const mountView = () => mount(AnimeTimelineView, { global: { stubs: { ChannelMasthead: true, ChannelFooter: true } } })

describe('番剧时间表页面', () => {
  beforeEach(() => { model.videos.value = []; model.loading.value = false; model.error.value = ''; model.load.mockReset() })
  it('提供13日时间线及本地栏目导航，排期空态如实呈现', () => {
    const wrapper = mountView()
    expect(model.load).toHaveBeenCalledOnce()
    expect(wrapper.findAll('.timeline-head')).toHaveLength(13)
    expect(wrapper.findAll('.timeline-column')).toHaveLength(13)
    expect(wrapper.find('[aria-current="page"]').attributes('href')).toBe('/anime/timeline')
    expect(wrapper.text()).toContain('本站暂未发布番剧排期')
    expect(wrapper.findAll('.timeline-season')).toHaveLength(0)
    wrapper.unmount()
  })
  it('左右按钮真实移动日期窗口并约束边界', async () => {
    const wrapper = mountView()
    const previous = wrapper.find('[aria-label="查看前一天"]')
    await previous.trigger('click')
    expect(wrapper.find('.timeline-track').attributes('style')).toContain('-1120px')
    for (let i = 0; i < 10; i++) await previous.trigger('click')
    expect(previous.attributes('disabled')).toBeDefined()
    expect(wrapper.find('.timeline-track').attributes('style')).toContain('-0px')
    await wrapper.find('[aria-label="查看后一天"]').trigger('click')
    expect(wrapper.find('.timeline-track').attributes('style')).toContain('-280px')
    wrapper.unmount()
  })
  it('请求错误保留重试，且不伪装为空排期', async () => {
    model.error.value = '番剧内容加载失败，请稍后重试'
    const wrapper = mountView()
    expect(wrapper.find('[role="alert"]').text()).toContain('加载失败')
    expect(wrapper.text()).not.toContain('本站暂未发布番剧排期')
    await wrapper.find('[role="alert"] button').trigger('click')
    expect(model.load).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
