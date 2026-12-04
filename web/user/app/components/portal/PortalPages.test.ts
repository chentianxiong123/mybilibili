import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { biliSiteHref } from '@/utils/biliSiteRoutes'
import { portalShortcuts } from '@/utils/portalRoutes'
import ActivityCenterView from '@/views/web/ActivityCenterView.vue'
import ClassroomView from '@/views/web/ClassroomView.vue'
import CommunityCenterView from '@/views/web/CommunityCenterView.vue'
import MusicCenterView from '@/views/web/MusicCenterView.vue'
import { useAppStore } from '@/stores/app'

const mocks = vi.hoisted(() => ({ entries: vi.fn(), videos: vi.fn(), participate: vi.fn(), authenticated: true }))
vi.mock('@/api/portal', () => ({ portalApi: mocks }))
vi.mock('@/utils/auth', () => ({ hasAuthSession: () => mocks.authenticated }))
vi.mock('@/components/site/headerBar/HeaderBar.vue', () => ({ default: { template: '<header />' } }))
const route = reactive({ hash: '#/list' })
const detail = { props: ['entry'], template: '<div v-if="entry" role="dialog"><h2>{{ entry.title }}</h2><p>{{ entry.content }}</p><slot /></div>' }
function response(list: any[] = [], total = list.length) { return { code: 200, data: { list, total } } }
const video = { id: 39, title: '本站歌曲', coverUrl: '/uploads/test.webp', author: '音乐作者', userId: 2, views: 259, duration: '01:30' }
let pinia: ReturnType<typeof createPinia>
const wrappers: any[] = []
function render(component: any) {
  const wrapper = mount(component, { global: { plugins: [pinia], stubs: { PortalDetail: detail } } })
  wrappers.push(wrapper)
  return wrapper
}
beforeEach(() => {
  vi.clearAllMocks()
  pinia = createPinia(); setActivePinia(pinia)
  mocks.authenticated = true
  route.hash = '#/list'
  mocks.entries.mockResolvedValue(response())
  mocks.videos.mockResolvedValue(response())
  vi.stubGlobal('useNuxtApp', () => ({ $biliSiteHref: biliSiteHref }))
  vi.stubGlobal('useHead', vi.fn())
  vi.stubGlobal('useRoute', () => route)
  vi.stubGlobal('useRouter', () => ({ replace: async ({ hash }: any) => { route.hash = hash } }))
})
afterEach(() => { wrappers.splice(0).forEach(w => w.unmount()); vi.unstubAllGlobals() })

describe('local portal pages', () => {
  it('builds all four homepage shortcuts on their assigned local service', () => {
    expect(portalShortcuts.map(e => biliSiteHref(e.family, e.path))).toEqual([
      'http://www.bili.localhost/blackboard/era/reward-activity-list-page.html#/list',
      'http://www.bili.localhost/cheese/',
      'http://www.bili.localhost/blackboard/activity-5zJxM3spoS.html',
      'http://music.bili.localhost/pc/music-center/',
    ])
  })

  it('loads only the signed-in user’s participated activities when the tab changes', async () => {
    const w = render(ActivityCenterView); await flushPromises()
    await w.findAll('.activity-tabs button')[1].trigger('click'); await flushPromises()
    expect(route.hash).toBe('#/mine')
    expect(mocks.entries).toHaveBeenLastCalledWith('activity', 1, 20, true)
    expect(w.text()).toContain('你还没有参与活动')
  })

  it('opens the existing login dialog before requesting private activities', async () => {
    mocks.authenticated = false
    const w = render(ActivityCenterView); await flushPromises()
    await w.findAll('.activity-tabs button')[1].trigger('click'); await flushPromises()
    expect(useAppStore().openLogin).toBe(true)
    expect(mocks.entries).toHaveBeenCalledTimes(1)
    expect(route.hash).toBe('#/list')
  })

  it('persists activity participation through the local API', async () => {
    mocks.entries.mockResolvedValue(response([{ id: 8, title: '本站活动', content: '活动说明', tags: [], joined: false }]))
    mocks.participate.mockResolvedValue({ code: 200, data: { joined: true } })
    const w = render(ActivityCenterView); await flushPromises()
    await w.get('.activity-card').trigger('click')
    await w.get('.participation').trigger('click'); await flushPromises()
    expect(mocks.participate).toHaveBeenCalledWith(8, true)
    expect(w.get('.participation').text()).toBe('取消参与')
  })

  it('disables participation in ended activities', async () => {
    mocks.entries.mockResolvedValue(response([{ id: 8, title: '结束的活动', tags: [], joined: false, endsAt: '2000-01-01T00:00:00Z' }]))
    const w = render(ActivityCenterView); await flushPromises()
    await w.get('.activity-card').trigger('click')
    expect(w.get('.participation').attributes('disabled')).toBeDefined()
  })

  it('offers retry after an API failure and renders honest empty content', async () => {
    mocks.entries.mockRejectedValueOnce(new Error('offline')).mockResolvedValue(response())
    const w = render(ActivityCenterView); await flushPromises()
    expect(w.get('[role="alert"]').text()).toContain('加载失败')
    await w.get('[role="alert"] button').trigger('click'); await flushPromises()
    expect(w.text()).toContain('暂无已发布活动')
  })

  it('filters learning videos and links a published course to its local manuscript', async () => {
    mocks.entries.mockResolvedValue(response([{ id: 9, title: '本站课程', content: '课程说明', manuscriptId: 66 }]))
    mocks.videos.mockResolvedValue(response([video], 19))
    const w = render(ClassroomView); await flushPromises()
    await w.get('.course-search input').setValue('函数')
    await w.get('.course-search').trigger('submit'); await flushPromises()
    expect(mocks.videos).toHaveBeenLastCalledWith('learning', 'newest', 1, 12, '函数', 0)
    await w.findAll('.learning-filters > button')[1].trigger('click'); await flushPromises()
    expect(mocks.videos).toHaveBeenLastCalledWith('learning', 'newest', 1, 12, '函数', 201)
    await w.get('.course-card').trigger('click')
    expect(w.get('.start-learning').attributes('href')).toBe('http://www.bili.localhost/video/66')
    expect(w.text()).not.toContain('券后')
  })

  it('renders local rule and announcement details as text', async () => {
    mocks.entries.mockImplementation((kind: string) => Promise.resolve(response([{ id: kind === 'rule' ? 1 : 2, title: kind === 'rule' ? '本站社区公约' : '本站公告', content: '<script>unsafe</script>' }])))
    const w = render(CommunityCenterView); await flushPromises()
    await w.get('.rule-links button').trigger('click')
    expect(w.get('[role="dialog"]').text()).toContain('<script>unsafe</script>')
    expect(w.find('[role="dialog"] script').exists()).toBe(false)
    expect(w.findAll('a').every(a => (a.attributes('href') || '').includes('bili.localhost'))).toBe(true)
  })

  it('uses local music videos for new releases and cumulative play rankings', async () => {
    mocks.videos.mockResolvedValue(response([video, { ...video, id: 51, title: '另一首本站歌曲' }]))
    const w = render(MusicCenterView); await flushPromises()
    expect(mocks.videos).toHaveBeenCalledWith('music', 'newest', 1, 11, '')
    expect(mocks.videos).toHaveBeenCalledWith('music', 'hot', 1, 20)
    expect(w.get('.music-feature-card').attributes('href')).toBe('http://www.bili.localhost/video/39')
    expect(w.text()).toContain('累计播放量排序')
    expect(w.find('a[href*="bilibili.com"]').exists()).toBe(false)
    await w.get('.music-heading input').setValue('另一首')
    await w.get('.music-heading form').trigger('submit'); await flushPromises()
    expect(mocks.videos).toHaveBeenLastCalledWith('music', 'newest', 1, 11, '另一首')
  })
})
