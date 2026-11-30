import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

vi.mock('element-plus', () => ({
  ElMessage: { error: vi.fn(), success: vi.fn() },
}))

vi.mock('@element-plus/icons-vue', () => ({
  User: { name: 'User', render: () => {} },
  Lock: { name: 'Lock', render: () => {} },
  Message: { name: 'Message', render: () => {} },
  VideoPlay: { name: 'VideoPlay', render: () => {} },
}))

vi.mock('@/api/client', () => ({
  userApi: {
    login: vi.fn(),
    register: vi.fn(),
  },
}))

// 动态导入 component，确保 mock 已生效
import LoginRegister from './LoginRegister.vue'
import { userApi } from '@/api/client'
import { ElMessage } from 'element-plus'

function createWrapper() {
  return mount(LoginRegister, {
    global: {
      stubs: {
        'el-input': { template: '<div><input :placeholder="placeholder" /></div>', props: ['modelValue', 'placeholder', 'type', 'prefixIcon'] },
        'el-checkbox': { template: '<div><input type="checkbox" /></div>', props: ['modelValue'] },
        'el-icon': { template: '<span><slot /></span>' },
      },
    },
  })
}

describe('LoginRegister.vue', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('默认显示登录表单', () => {
    const wrapper = createWrapper()
    expect(wrapper.find('.login-register').exists()).toBe(true)
    expect(wrapper.find('.submit').exists()).toBe(true)
    expect(wrapper.text()).toContain('登录')
    expect(wrapper.text()).toContain('还没有账号')
  })

  it('点击注册链接切换到注册表单', async () => {
    const wrapper = createWrapper()
    await wrapper.find('.switch-btn').trigger('click')
    await nextTick()
    expect(wrapper.text()).toContain('注册')
    expect(wrapper.text()).toContain('已有账号')
    expect(wrapper.find('.register-title').exists()).toBe(true)
  })

  it('点击登录链接从注册切回登录', async () => {
    const wrapper = createWrapper()
    // 切到注册
    await wrapper.find('.switch-btn').trigger('click')
    await nextTick()
    // 切回登录
    const switchBtns = wrapper.findAll('.switch-btn')
    await switchBtns[switchBtns.length - 1].trigger('click')
    await nextTick()
    expect(wrapper.text()).toContain('登录')
    expect(wrapper.text()).toContain('还没有账号')
  })

  it('空用户名登录触发校验错误', async () => {
    const wrapper = createWrapper()
    await wrapper.find('.submit').trigger('click')
    expect(ElMessage.error).toHaveBeenCalled()
  })

  it('空字段注册触发校验错误', async () => {
    const wrapper = createWrapper()
    // 切到注册
    await wrapper.find('.switch-btn').trigger('click')
    await nextTick()
    // 点注册按钮（空字段）
    await wrapper.find('.submit').trigger('click')
    expect(ElMessage.error).toHaveBeenCalled()
  })

  it('2FA: 后端要求动态码时显示输入框并带 code 重试', async () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any
    vm.loginForm.username = 'alice'
    vm.loginForm.password = 'Password1'
    // 第一次：后端要求 2FA
    ;(userApi.login as any).mockResolvedValueOnce({ data: { code: 403, message: 'invalid or missing 2fa code', data: null } })
    await vm.handleLogin()
    await nextTick()
    expect(vm.twoFactorRequired).toBe(true)
    const call1 = (userApi.login as any).mock.calls.at(-1)
    expect(call1[5]).toBeUndefined()
    // 第二次：带动态码重试
    vm.twoFactorCode = '123456'
    ;(userApi.login as any).mockResolvedValueOnce({ data: { code: 200, data: { user: { id: 1 } } } })
    await vm.handleLogin()
    const call2 = (userApi.login as any).mock.calls.at(-1)
    expect(call2[5]).toBe('123456')
  })
})
