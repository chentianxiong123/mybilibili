import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import {
  legacyPersonalCenterRedirect,
  legacyProfileRedirect,
  userSpacePath,
} from './routeAliases'

describe('legacy route aliases', () => {
  it('profile 主路由统一到 space 主页', () => {
    expect(legacyProfileRedirect(42)).toBe('/space/42')
    expect(legacyProfileRedirect('42', 'home')).toBe('/space/42')
    expect(legacyProfileRedirect(42, 'interests')).toBe('/space/42')
  })

  it('profile 子标签映射到现有 space 子路由', () => {
    expect(legacyProfileRedirect(42, 'dynamic')).toBe('/space/42/dynamic')
    expect(legacyProfileRedirect(42, 'submissions')).toBe('/space/42/video')
    expect(legacyProfileRedirect(42, 'collections')).toBe('/space/42/collections')
    expect(legacyProfileRedirect(42, 'favorites')).toBe('/space/42/favlist')
    expect(legacyProfileRedirect(42, 'following')).toBe('/space/42/fans/follow')
    expect(legacyProfileRedirect(42, 'followers')).toBe('/space/42/fans/fans')
    expect(legacyProfileRedirect(42, 'settings')).toBe('/space/42/setting')
    expect(legacyProfileRedirect(42, 'search')).toBe('/space/42/video')
  })

  it('未知 profile 子标签回退到 space 主页', () => {
    expect(legacyProfileRedirect(42, 'unknown')).toBe('/space/42')
  })

  it('用户 id 会做路径转义', () => {
    expect(userSpacePath('a/b')).toBe('/space/a%2Fb')
  })

  it('personal-center 子页统一到 account-center', () => {
    expect(legacyPersonalCenterRedirect('home')).toBe('/account-center/home')
    expect(legacyPersonalCenterRedirect('info')).toBe('/account-center/info')
    expect(legacyPersonalCenterRedirect('avatar')).toBe('/account-center/avatar')
    expect(legacyPersonalCenterRedirect('login-logs')).toBe('/account-center/login-logs')
    expect(legacyPersonalCenterRedirect('unknown')).toBe('/account-center/home')
  })
})

describe('legacy route residue guard', () => {
  it('页面与组件不再硬编码旧 profile/personal-center 路由', () => {
    const appRoot = resolve(process.cwd(), 'app')
    const allowedApiFiles = new Set(['api/profile.ts'])
    const forbidden = /(['"`])\/(?:personal-center(?:\/|['"`])|profile(?:\/(?!init\/)|['"`]))/g
    const violations: string[] = []

    const walk = (dir: string) => {
      for (const entry of readdirSync(dir, { withFileTypes: true })) {
        const fullPath = join(dir, entry.name)
        if (entry.isDirectory()) {
          walk(fullPath)
          continue
        }
        if (!/\.(?:vue|ts|js)$/.test(entry.name) || entry.name.includes('.test.')) continue
        const relPath = relative(appRoot, fullPath).replaceAll('\\', '/')
        if (allowedApiFiles.has(relPath)) continue
        const source = readFileSync(fullPath, 'utf8')
        if (forbidden.test(source)) violations.push(relPath)
        forbidden.lastIndex = 0
      }
    }

    walk(appRoot)
    expect(violations).toEqual([])
  })
})
