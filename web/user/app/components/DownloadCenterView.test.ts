import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import DownloadCenterView from '@/views/web/DownloadCenterView.vue'

describe('DownloadCenterView', () => {
  it('offers the local web app and eight selectable platforms without external package URLs', async () => {
    const wrapper = mount(DownloadCenterView, { global: { stubs: { HeaderBar: true } } })
    const webEntry = wrapper.get('a.web-entry')
    expect(webEntry.attributes('href')).toBe('/')
    expect(webEntry.attributes('target')).toBe('_blank')

    const choices = wrapper.findAll('button.platform-choice')
    expect(choices).toHaveLength(8)
    expect(choices[0].attributes('aria-pressed')).toBe('true')
    expect(choices[0].attributes('aria-label')).toContain('安装包暂未发布')
    expect(wrapper.findAll('a[href^="https://"]')).toHaveLength(0)
    expect(wrapper.get('[role="status"]').text()).toContain('安卓版 · 安装包暂未发布')

    await choices[7].trigger('click')
    expect(wrapper.findAll('button.platform-choice')[7].attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[role="status"]').text()).toContain('TV版 · 安装包暂未发布')
  })
})
