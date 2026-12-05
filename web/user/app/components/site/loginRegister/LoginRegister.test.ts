import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

vi.mock('element-plus', () => ({
  ElMessage: { error: vi.fn(), success: vi.fn(), warning: vi.fn() },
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

const wrappers: ReturnType<typeof mount>[] = []
function createWrapper() {
  const wrapper = mount(LoginRegister, {
    global: {
      stubs: {
        'el-input': { template: '<div><input :placeholder="placeholder" /></div>', props: ['modelValue', 'placeholder', 'type', 'prefixIcon'] },
        'el-checkbox': { template: '<div><input type="checkbox" /></div>', props: ['modelValue'] },
        'el-icon': { template: '<span><slot /></span>' },
      },
    },
  })
  wrappers.push(wrapper)
  return wrapper
}

describe('LoginRegister.vue', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })
  afterEach(() => {
    wrappers.splice(0).forEach(wrapper => wrapper.unmount())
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

  it('短信登录标签切换到手机号和验证码面板', async () => {
    const wrapper = createWrapper()
    await wrapper.findAll('.tabs_wp div')[2].trigger('click')
    await nextTick()
    expect(wrapper.find('.sms-fields').exists()).toBe(true)
    expect(wrapper.find('.login-fields:not(.sms-fields)').exists()).toBe(false)
    expect(wrapper.text()).toContain('+86')
    expect(wrapper.text()).toContain('获取验证码')
    expect(wrapper.find('.sms-phone-field .sms-send-code').exists()).toBe(true)
    expect(wrapper.find('.login-register-button').exists()).toBe(false)
    expect(wrapper.find('.submit').text()).toBe('登录/注册')
  })

  it('区号可切换，选择后关闭列表且密码表单可切回', async () => {
    const wrapper = createWrapper()
    await wrapper.findAll('.tabs_wp div')[2].trigger('click')
    await wrapper.find('.sms-country-code').trigger('click')
    const option = wrapper.findAll('.sms-country-option').find(item => item.text().includes('+852'))!
    await option.trigger('click')
    expect(wrapper.find('.sms-country-code').text()).toContain('+852')
    expect(wrapper.find('.sms-country-menu').exists()).toBe(false)
    await wrapper.findAll('.tabs_wp div')[0].trigger('click')
    expect(wrapper.find('.sms-fields').exists()).toBe(false)
    expect(wrapper.find('.login-register-button').exists()).toBe(true)
  })

  it('短信验证码格式错误时阻止登录，不调用密码接口', async () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any
    vm.smsForm.phone = '13800138000'
    vm.smsForm.code = '12ab'
    await vm.handleSmsLogin()
    expect(ElMessage.error).toHaveBeenCalledWith('请输入6位短信验证码')
    expect(userApi.login).not.toHaveBeenCalled()
  })

  it('短信回车只提示一次，卸载后不会保留键盘监听', async () => {
    const wrapper = createWrapper()
    await wrapper.findAll('.tabs_wp div')[2].trigger('click')
    const vm = wrapper.vm as any
    vm.smsForm.phone = '13800138000'
    vm.smsForm.code = '123456'
    await wrapper.find('.sms-code-field input').trigger('keydown', { key: 'Enter', keyCode: 13 })
    expect(ElMessage.warning).toHaveBeenCalledTimes(1)
    expect(userApi.login).not.toHaveBeenCalled()
    wrapper.unmount()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 13 }))
    expect(ElMessage.warning).toHaveBeenCalledTimes(1)
  })

  it('手机号不合法时不发送短信验证码', async () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any
    vm.loginMode = 'sms'
    await vm.handleSendSmsCode()
    expect(ElMessage.error).toHaveBeenCalledWith('请输入正确的手机号')
  })

  it('有效手机号提示短信服务未接入且不发起伪造请求', async () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any
    vm.smsForm.phone = '13800138000'
    await vm.handleSendSmsCode()
    expect(ElMessage.warning).toHaveBeenCalledWith('短信验证码服务暂未接入，请使用密码登录')
    expect(userApi.login).not.toHaveBeenCalled()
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
