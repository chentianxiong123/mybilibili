/**
 * 账号设置表单的后端真实路由。
 *
 * 依据 services/core/internal/user/user_extend_handler.go 的路由注册：
 *   POST /user/password/forgot —— 邮箱验证码重置密码（email / code / newPassword）
 *   PUT  /user/{id}           —— 更新本人资料（nickname / signature / bio / gender / cover）
 *   POST /user/me/avatar      —— 更新头像（JSON { avatar: dataURL }）
 *   POST /user/email/code     —— 发送邮箱验证码
 *
 * 旧前端用的 /user/password/update、/user/info/update、/user/avatar/update
 * 后端都不存在，请求必然 404（或被兜底成其它操作导致数据被清空），不要再使用。
 */
export const PASSWORD_RESET_ROUTE = '/user/password/forgot'
export const EMAIL_CODE_ROUTE = '/user/email/code'
export const AVATAR_UPDATE_ROUTE = '/user/me/avatar'

export function profileUpdateRoute(uid: string | number): string {
  return `/user/${uid}`
}

/** 提交前的表单校验：任何错误都返回提示文案，调用方必须立即 return 阻止请求。 */
export function passwordFormError(form: {
  email: string
  code: string
  newPassword: string
  confirmPassword: string
}): string | null {
  if (!form.email.trim()) return '请填写注册邮箱'
  if (!form.code.trim()) return '请填写邮箱验证码'
  if (!form.newPassword) return '请填写新密码'
  if (form.newPassword !== form.confirmPassword) return '两次输入的新密码不一致'
  return null
}

export const LEGACY_ACCOUNT_ROUTES = [
  '/user/password/update',
  '/user/info/update',
  '/user/avatar/update',
] as const
