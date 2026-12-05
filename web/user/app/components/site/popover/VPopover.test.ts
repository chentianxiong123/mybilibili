import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import VPopover from './VPopover.vue'

afterEach(() => { vi.useRealTimers(); document.body.innerHTML = '' })
describe('悬浮面板交互', () => {
  it('可从入口移动到面板，离开后关闭；键盘可展开、Escape关闭', async () => {
    vi.useFakeTimers()
    const wrapper = mount(VPopover, { attachTo: document.body, slots: { reference: '<button>入口</button>', content: '<a href="/">面板链接</a>' } })
    const trigger = wrapper.get('button').element.parentElement!
    trigger.dispatchEvent(new MouseEvent('mouseenter'))
    await vi.advanceTimersByTimeAsync(110)
    expect(document.querySelector('.popShow-bottom')).not.toBeNull()
    wrapper.element.dispatchEvent(new MouseEvent('mouseleave'))
    document.querySelector('.v-popover')!.dispatchEvent(new MouseEvent('mouseenter'))
    await vi.advanceTimersByTimeAsync(550)
    expect(document.querySelector('.popShow-bottom')).not.toBeNull()
    document.querySelector('.v-popover')!.dispatchEvent(new MouseEvent('mouseleave'))
    await vi.advanceTimersByTimeAsync(550)
    expect((document.querySelector('.v-popover-content') as HTMLElement).style.display).toBe('none')
    await wrapper.get('button').trigger('focusin')
    await nextTick()
    expect(document.querySelector('.popShow-bottom')).not.toBeNull()
    await wrapper.get('button').trigger('keydown', { key: 'Escape' })
    await vi.advanceTimersByTimeAsync(350)
    expect((document.querySelector('.v-popover-content') as HTMLElement).style.display).toBe('none')
    wrapper.unmount()
  })
  it('右侧入口面板保持在视口内，resize后重新定位', async () => {
    const wrapper = mount(VPopover, { attachTo: document.body, props: { align: 'end', gap: 0 }, slots: { reference: '<button>投稿</button>', content: '投稿入口' } })
    const trigger = wrapper.get('button').element.parentElement!
    const rect = vi.spyOn(trigger, 'getBoundingClientRect').mockReturnValue({ left: 950, right: 990, top: 15, bottom: 49, width: 40, height: 34 } as DOMRect)
    const panel = document.querySelector('.v-popover') as HTMLElement
    Object.defineProperty(document.documentElement, 'clientWidth', { configurable: true, value: 1000 })
    Object.defineProperty(panel, 'offsetWidth', { configurable: true, value: 242 })
    await wrapper.get('button').trigger('focusin'); await nextTick()
    expect(panel.style.left).toBe('748px')
    expect(panel.style.top).toBe('49px')
    rect.mockReturnValue({ left: 700, right: 740, top: 15, bottom: 49, width: 40, height: 34 } as DOMRect)
    window.dispatchEvent(new Event('resize')); await nextTick()
    expect(panel.style.left).toBe('498px')
    wrapper.unmount()
    delete (document.documentElement as any).clientWidth
  })
})
