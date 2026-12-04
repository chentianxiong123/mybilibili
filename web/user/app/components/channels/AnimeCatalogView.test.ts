import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive, ref } from 'vue'
import AnimeCatalogView from '@/views/web/AnimeCatalogView.vue'

const route = reactive({ query: {} as Record<string, string | number>, hash: '' })
const replace = vi.fn(async (location: any) => { route.query = location.query; route.hash = location.hash || '' })
const model = { videos: ref<any[]>([]), loading: ref(false), error: ref(''), load: vi.fn() }
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ replace }) }))
vi.mock('@/composables/useAnimeChannel', () => ({ useAnimeChannel: () => model, animeIndexYears: () => [2027, 2026, 2025] }))
const mountView = () => mount(AnimeCatalogView, { global: { stubs: { ChannelMasthead: true, ChannelFooter: true } } })

describe('番剧索引页', () => {
  beforeEach(() => {
    route.query = {}; route.hash = ''; replace.mockClear(); model.load.mockReset()
    model.videos.value = []; model.loading.value = false; model.error.value = ''
  })
  it('空数据仍显示筛选壳，且没有捏造作品', () => {
    const wrapper = mountView()
    expect(model.load).toHaveBeenCalledOnce()
    expect(wrapper.findAll('.filter-block')).toHaveLength(9)
    expect(wrapper.findAll('.catalog-item')).toHaveLength(0)
    expect(wrapper.text()).toContain('还没有番剧内容')
    wrapper.unmount()
  })
  it('筛选写入地址、重置分页，清除筛选可恢复内容', async () => {
    model.videos.value = [{ manuscriptId: 1, title: '本站日常动画', href: '/video/BVLOCAL', subtitle: '', manuscript: { styles: ['日常'] } }]
    route.query = { page: 2 }
    const wrapper = mountView()
    const style = wrapper.findAll('.filter-block').find(block => block.find('.filter-name').text() === '风格')!
    await style.findAll('button').find(button => button.text() === '热血')!.trigger('click')
    await flushPromises()
    expect(replace).toHaveBeenLastCalledWith({ path: '/anime/index', query: { order: 'followers', style: '热血', page: 1 }, hash: '' })
    expect(wrapper.text()).toContain('暂无符合筛选条件的番剧')
    await wrapper.find('.catalog-state button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.catalog-item-title').attributes('href')).toBe('/video/BVLOCAL')
    wrapper.unmount()
  })
  it('请求失败时提供实际重试动作', async () => {
    model.error.value = '番剧内容加载失败，请稍后重试'
    const wrapper = mountView()
    await wrapper.find('[role="alert"] button').trigger('click')
    expect(model.load).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
