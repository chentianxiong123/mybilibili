import { describe, expect, it, vi } from 'vitest'
import { shallowMount } from '@vue/test-utils'
import { biliSiteHref } from '@/utils/biliSiteRoutes'
import HeaderBar from './HeaderBar.vue'

vi.mock('@/api/search', () => ({ default: { getHotSearch: vi.fn() } }))
const mountHeader = (props = {}, state = { isLogin: false, user: {}, msgUnread: [0, 0, 0, 0, 0], trendings: [] }) => shallowMount(HeaderBar, {
  props,
  global: {
    mocks: {
      $biliSiteHref: (family: Parameters<typeof biliSiteHref>[0], path: string) => biliSiteHref(family, path),
      $biliSiteNavigate: vi.fn(),
      $store: { state },
    },
    stubs: { HeaderMenuLink: false, HeaderNavPanel: true, VPopover: { template: '<div><slot name="reference" /></div>' }, ElInput: true, ElDialog: true, ElIcon: true, CircleCloseFilled: true, Close: true },
  },
})

describe('顶部板块入口', () => {
  it('完整导航通过原生链接访问新板块，而不再提示功能未开放', () => {
    const wrapper = mountHeader({ fullNavigation: true })
    const links = wrapper.find('.left-entry').findAll('a')
    expect(links.map(link => link.attributes('href'))).toEqual([
      'http://www.bili.localhost/anime/', 'http://live.bili.localhost/', 'http://game.bili.localhost/platform',
      'http://show.bili.localhost/platform/home.html', 'http://manga.bili.localhost/',
      'http://www.bili.localhost/match/home/', 'http://app.bili.localhost/',
    ])
    for (const link of links) {
      expect(link.attributes('target')).toBe('_blank')
      expect(link.attributes('rel')).toContain('noopener')
    }
    wrapper.unmount()
  })
  it('兼容已有空间导航且不会显示重复漫画入口', () => {
    const wrapper = mountHeader({ isSpaceHeader: true })
    expect(wrapper.findAll('.left-entry a[href="http://manga.bili.localhost/"]')).toHaveLength(1)
    expect(wrapper.find('.left-entry a[href="http://www.bili.localhost/match/home/"]').exists()).toBe(true)
    wrapper.unmount()
  })
  it('普通页保留现有入口顺序，番剧游戏会员购也可打开本地页面', () => {
    const wrapper = mountHeader()
    expect(wrapper.find('.left-entry').findAll('a').map(link => link.attributes('href'))).toEqual([
      'http://www.bili.localhost/anime/', 'http://manga.bili.localhost/', 'http://live.bili.localhost/',
      'http://game.bili.localhost/platform', 'http://show.bili.localhost/platform/home.html', 'http://app.bili.localhost/',
    ])
    wrapper.unmount()
  })
  it('登录状态没有有效 UID 时不生成非法空间链接', () => {
    const wrapper = mountHeader({}, { isLogin: true, user: {}, msgUnread: [0, 0, 0, 0, 0], trendings: [] })
    expect(wrapper.find('.default-login').exists()).toBe(true)
    expect(wrapper.find('.header-avatar-wrap--container').exists()).toBe(false)
    expect(wrapper.html()).not.toContain('/undefined')
    wrapper.unmount()
  })
  it('首页活动、赛事与大会员在未登录时可见且链接留在本站', () => {
    const wrapper = mountHeader({ fullNavigation: true, activityEntry: true })
    expect(wrapper.findAll('.left-entry a').map(link => link.text())).toEqual(['番剧', '直播', '游戏中心', '会员购', '漫画', '赛事', '活动', '下载客户端'])
    expect(wrapper.get('.activity-trigger').attributes('href')).toBe('http://www.bili.localhost/blackboard/era/reward-activity-list-page.html#/list')
    expect(wrapper.get('.vip-wrap a').attributes('href')).toBe('http://account.bili.localhost/big')
    wrapper.unmount()
  })
})
