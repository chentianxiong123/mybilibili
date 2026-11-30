import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const mocks = vi.hoisted(() => ({
  getProfile: vi.fn(),
  getCategoryList: vi.fn(),
}))

vi.mock('@/api/profile', () => ({
  profileApi: { getProfile: mocks.getProfile },
}))

vi.mock('@/api/client', () => ({
  categoryApi: { getCategoryList: mocks.getCategoryList },
}))

import InterestsPanel from './InterestsPanel.vue'

const makeWrapper = () =>
  mount(InterestsPanel, {
    props: { userId: 42, isOwnSpace: true },
    global: {
      stubs: {
        'el-skeleton': { template: '<div class="skeleton-stub"><slot /></div>' },
        'el-empty': { template: '<div class="empty-stub"><slot /></div>' },
      },
    },
  })

beforeEach(() => {
  vi.clearAllMocks()
  mocks.getCategoryList.mockResolvedValue([
    { id: 7, name: '科技' },
    { id: 9, name: '运动' },
  ])
})

describe('InterestsPanel 字段对齐', () => {
  it('使用后端 favorite_categories/tags/count/weight 字段渲染真实数据', async () => {
    mocks.getProfile.mockResolvedValue({
      code: 200,
      data: {
        user_id: 42,
        favorite_categories: [7, 9],
        category_weights: { 7: 5, 9: 2 },
        tags: ['游戏', '编程'],
        tag_weights: { 游戏: 8, 编程: 3 },
        watch_count: 12,
        like_count: 4,
        collect_count: 2,
        updated_at: '2026-11-30T10:00:00Z',
      },
    })

    const w = makeWrapper()
    await flushPromises()

    const text = w.text()
    // 真实字段（旧组件读 categoryWeights/totalWatchCount → 永远空）
    expect(text).toContain('科技')
    expect(text).toContain('运动')
    expect(text).toContain('游戏')
    expect(text).toContain('编程')
    expect(text).not.toContain('暂无兴趣数据')
    // 统计来自 watch_count/like_count/collect_count
    const stats = w.findAll('.stat-card').map((card) => card.text())
    expect(stats[0]).toContain('12')
    expect(stats[1]).toContain('4')
    expect(stats[2]).toContain('2')
    expect(stats[3]).toContain('18') // 12+4+2
    // 权重展示
    expect(text).toContain('×8')
    expect(w.findAll('.bar-value').map((el) => el.text())).toEqual(['5', '2'])
  })

  it('老画像只有去重列表时按列表顺序展示权重', async () => {
    mocks.getProfile.mockResolvedValue({
      code: 200,
      data: {
        favorite_categories: [9],
        tags: ['音乐'],
        watch_count: '3',
        like_count: '1',
        collect_count: 0,
      },
    })

    const w = makeWrapper()
    await flushPromises()
    expect(w.text()).toContain('运动')
    expect(w.text()).toContain('音乐')
    expect(w.findAll('.bar-value')[0].text()).toBe('1')
    expect(w.findAll('.stat-card')[0].text()).toContain('3')
  })

  it('无画像数据时展示空状态', async () => {
    mocks.getProfile.mockResolvedValue({
      code: 200,
      data: { watch_count: 0, like_count: 0, collect_count: 0 },
    })

    const w = makeWrapper()
    await flushPromises()
    expect(w.find('.empty-stub').exists()).toBe(true)
  })
})
