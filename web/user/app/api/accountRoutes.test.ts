import { describe, it, expect } from 'vitest'
import {
  PASSWORD_RESET_ROUTE,
  EMAIL_CODE_ROUTE,
  AVATAR_UPDATE_ROUTE,
  LEGACY_ACCOUNT_ROUTES,
  profileUpdateRoute,
  passwordFormError,
} from './accountRoutes'

describe('账号设置表单路由', () => {
  it('只使用后端 user_extend_handler.go 注册的真实路由', () => {
    expect(PASSWORD_RESET_ROUTE).toBe('/user/password/forgot')
    expect(EMAIL_CODE_ROUTE).toBe('/user/email/code')
    expect(AVATAR_UPDATE_ROUTE).toBe('/user/me/avatar')
    expect(profileUpdateRoute(42)).toBe('/user/42')
  })

  it('不再包含三个不存在的旧路由', () => {
    expect(LEGACY_ACCOUNT_ROUTES).toEqual([
      '/user/password/update',
      '/user/info/update',
      '/user/avatar/update',
    ])
    expect(LEGACY_ACCOUNT_ROUTES).not.toContain(PASSWORD_RESET_ROUTE)
    expect(LEGACY_ACCOUNT_ROUTES).not.toContain(AVATAR_UPDATE_ROUTE)
    expect(profileUpdateRoute(42)).not.toBe('/user/info/update')
  })

  it('两次密码不一致时校验报错，submit 必须立即 return', () => {
    expect(passwordFormError({
      email: 'a@b.com',
      code: '123456',
      newPassword: 'new-pass',
      confirmPassword: 'different',
    })).toBe('两次输入的新密码不一致')
    expect(passwordFormError({
      email: 'a@b.com',
      code: '123456',
      newPassword: 'new-pass',
      confirmPassword: 'new-pass',
    })).toBe(null)
  })
})
