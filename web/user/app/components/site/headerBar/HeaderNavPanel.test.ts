import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { biliSiteHref } from '@/utils/biliSiteRoutes'
const mocks = vi.hoisted(() => ({ entries: vi.fn() }))
vi.mock('@/api/portal', () => ({ portalApi: { entries: mocks.entries } }))
import HeaderNavPanel from './HeaderNavPanel.vue'

beforeEach(() => {
  vi.clearAllMocks()
  vi.stubGlobal('useNuxtApp', () => ({ $biliSiteHref: biliSiteHref }))
})
afterEach(() => vi.unstubAllGlobals())

describe('导航悬浮内容', () => {
  it('活动只展示本站发布内容，失败后可重试，空数据不填充官方活动', async () => {
    mocks.entries.mockRejectedValueOnce(new Error('network'))
    const wrapper = mount(HeaderNavPanel, { props: { kind: 'activity' } })
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('加载失败')
    mocks.entries.mockResolvedValueOnce({ code: 200, data: { list: [], total: 0 } })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="status"]').text()).toContain('暂无已发布活动')
    expect(wrapper.find('.activity-item').exists()).toBe(false)
    expect(mocks.entries).toHaveBeenLastCalledWith('activity', 1, 3)
    wrapper.unmount()
  })
  it('已发布活动使用真实标题和封面，链接只指向本站活动列表', async () => {
    mocks.entries.mockResolvedValue({ code: 200, data: { list: [{ id: 7, title: '本站创作活动', summary: '活动简介', coverUrl: '/covers/local.jpg' }], total: 1 } })
    const wrapper = mount(HeaderNavPanel, { props: { kind: 'activity' } })
    await flushPromises()
    expect(wrapper.get('.activity-item').text()).toContain('本站创作活动')
    expect(wrapper.get('.activity-item img').attributes('src')).toBe('/covers/local.jpg')
    expect(wrapper.get('.activity-item').attributes('href')).toBe('http://www.bili.localhost/blackboard/era/reward-activity-list-page.html#/list')
    wrapper.unmount()
  })
  it('未登录投稿打开登录，登录后保留真实的投稿目标', async () => {
    const wrapper = mount(HeaderNavPanel, { props: { kind: 'upload', loggedIn: false } })
    const event = new MouseEvent('click', { bubbles: true, cancelable: true })
    wrapper.get('a').element.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(wrapper.emitted('login')).toHaveLength(1)
    await wrapper.setProps({ loggedIn: true })
    const loggedEvent = new MouseEvent('click', { bubbles: true, cancelable: true })
    wrapper.get('a').element.dispatchEvent(loggedEvent)
    expect(loggedEvent.defaultPrevented).toBe(false)
    expect(wrapper.get('a').attributes('href')).toBe('http://member.bili.localhost/platform/upload/text/new-article')
    wrapper.unmount()
  })
  it('下载和会员面板不伪造安装包、折扣与支付能力', () => {
    const download = mount(HeaderNavPanel, { props: { kind: 'download' } })
    expect(download.get('button').attributes('disabled')).toBeDefined()
    expect(download.get('a').attributes('href')).toBe('http://app.bili.localhost/')
    expect(download.text()).toContain('安装包暂未发布')
    const vip = mount(HeaderNavPanel, { props: { kind: 'vip' } })
    expect(vip.text()).toContain('权益服务暂未开放')
    expect(vip.get('a').attributes('href')).toBe('http://account.bili.localhost/big')
    expect(vip.text()).not.toMatch(/折起|限时|立即支付/)
    download.unmount(); vip.unmount()
  })
})
