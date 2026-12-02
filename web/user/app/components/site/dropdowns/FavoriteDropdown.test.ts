import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import FavoriteDropdown from './FavoriteDropdown.vue'
import api from '@/api/client'
import { getCurrentUserId } from '@/utils/auth'

vi.mock('@/api/client', () => ({ default: { get: vi.fn() } }))
vi.mock('@/utils/auth', () => ({ getCurrentUserId: vi.fn() }))

const mountDropdown = () => mount(FavoriteDropdown, {
  global: {
    stubs: {
      ElIcon: { template: '<span><slot /></span>' },
      ElButton: { template: '<button><slot /></button>' },
      Loading: true,
      VideoPlay: true,
    },
  },
})

describe('FavoriteDropdown 收藏接口契约', () => {
  beforeEach(() => {
    vi.resetAllMocks()
  })

  it('读取真实收藏夹与嵌套视频数据，显示收藏数量、时长和原作者', async () => {
    vi.mocked(getCurrentUserId).mockReturnValue(177)
    vi.mocked(api.get).mockResolvedValueOnce({
      code: 200,
      data: [{ id: 8, name: '技术收藏', user_id: 177, video_count: 2, visible: 1 }],
    }).mockResolvedValueOnce({
      code: 200,
      data: {
        list: [{
          video: { vid: '42', title: '收藏的视频', coverUrl: '/cover.webp', duration: 125, status: 1 },
          user: { uid: 12, nickname: '原视频作者' },
        }],
        page: 1,
        size: 5,
      },
    })

    const wrapper = mountDropdown()
    await flushPromises()

    expect(api.get).toHaveBeenNthCalledWith(1, '/favorites', { params: { uid: 177 } })
    expect(api.get).toHaveBeenNthCalledWith(2, '/favorites/8/videos', { params: { page: 1, pageSize: 5 } })
    expect(wrapper.find('.folder-name').text()).toBe('技术收藏')
    expect(wrapper.find('.folder-count').text()).toBe('2')
    expect(wrapper.find('.video-title').text()).toBe('收藏的视频')
    expect(wrapper.find('.video-thumbnail').attributes('src')).toBe('/cover.webp')
    expect(wrapper.find('.video-duration').text()).toBe('02:05')
    expect(wrapper.find('.video-uploader').text()).toBe('原视频作者')
    expect((wrapper.vm as any).favoriteVideos[0].id).toBe('42')
    wrapper.unmount()
  })

  it('收藏视频跳转到播放页而非投稿管理页', () => {
    const originalUrl = window.location.href
    const wrapper = mountDropdown()
    try {
      ;(wrapper.vm as any).handleVideoClick({ id: 'BVWRqAoUKLEbGi' })
      expect(window.location.pathname).toBe('/video/BVWRqAoUKLEbGi')
    } finally {
      window.location.href = originalUrl
      wrapper.unmount()
    }
  })

  it('未登录时不请求当前用户的收藏夹', async () => {
    vi.mocked(getCurrentUserId).mockReturnValue(0)
    const wrapper = mountDropdown()
    await flushPromises()

    expect(api.get).not.toHaveBeenCalled()
    expect(wrapper.find('.folder-list').text()).toContain('暂无收藏夹')
    wrapper.unmount()
  })
})
