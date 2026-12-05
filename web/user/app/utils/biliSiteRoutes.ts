import { categoryLandingIds, categorySlugIds } from './categoryRoutes'

export const biliSiteFamilies = ['www', 'live', 'space', 'app', 'game', 'manga', 'show', 'account', 'member', 'message', 'music'] as const

export type BiliSiteFamily = typeof biliSiteFamilies[number]

export function normalizeRootDomain(domain: string | undefined | null) {
  return String(domain || 'bili.localhost').trim().toLowerCase().replace(/^\.+|\.+$/g, '') || 'bili.localhost'
}

export function biliHostForFamily(family: BiliSiteFamily, rootDomain = 'bili.localhost') {
  return family + '.' + normalizeRootDomain(rootDomain)
}

export function biliFamilyForHostname(hostname: string, rootDomain = 'bili.localhost'): BiliSiteFamily | null {
  const host = String(hostname || '').toLowerCase().replace(/:\d+$/, '')
  // The bare localhost origin is the local entry point for the main site.
  if (host === 'localhost') return 'www'
  return biliSiteFamilies.find(family => host === biliHostForFamily(family, rootDomain)) ?? null
}

export function biliSiteHref(
  family: BiliSiteFamily,
  pathname: string,
  rootDomain = 'bili.localhost',
  protocol = 'http:',
  port = '',
) {
  const path = pathname.startsWith('/') ? pathname : '/' + pathname
  const pathOnly = path.split(/[?#]/, 1)[0]
  if (!isCanonicalBiliPath(family, pathOnly)) {
    throw new TypeError('Non-canonical path for site family: ' + family + ' ' + pathOnly)
  }
  const host = biliHostForFamily(family, rootDomain)
  return protocol + '//' + host + (port ? ':' + port : '') + path
}

const spacePath = /^\/(\d+)(?:\/(?:article|collections|dynamic|fans\/(?:fans|follow)|favlist|setting|video))?\/?$/
const accountPath = /^\/account\/(?:home|info|avatar|security|login-logs)\/?$/
const wwwPaths = [
  /^\/blackboard\/(?:era\/reward-activity-list-page|activity-5zJxM3spoS)\.html$/,
  /^\/cheese\/?$/,
  /^\/$/,
  /^\/anime\/?$/,
  /^\/anime\/(?:index|timeline)\/?$/,
  /^\/(?:c\/[a-z0-9-]+|documentary|guochuang|movie|tv|variety)\/?$/i,
  /^\/dynamic(?:\/[a-z0-9_-]+)?\/?$/i,
  /^\/match\/home\/?$/,
  /^\/medialist(?:\/create|\/[a-z0-9_-]+(?:\/edit)?)?\/?$/i,
  /^\/read\/home\/?$/,
  /^\/read\/cv\d+\/?$/i,
  /^\/search(?:\/(?:user|video))?\/?$/,
  /^\/v\/\d+(?:\/[a-z0-9_-]+)?\/?$/i,
  /^\/v\/popular\/(?:all|weekly|history)\/?$/,
  /^\/v\/popular\/rank\/[a-z0-9-]+\/?$/i,
  /^\/video\/[a-z0-9_-]+\/?$/i,
  /^\/account\/history\/?$/,
]
const memberPaths = [
  /^\/platform\/?$/,
  /^\/platform\/(?:home|comment|danmu|data-up|drafts|fans)\/?$/,
  /^\/platform\/upload-manager\/(?:appeal|manuscript|subtitle)\/?$/,
  /^\/platform\/upload\/dynamic\/?$/,
  /^\/platform\/upload\/text\/(?:new-article|new-edit)\/?$/,
  /^\/platform\/upload\/video\/frame\/?$/,
]
const nonCanonicalNumericCategoryIds = new Set([
  '0', '13', '23', '181',
  ...Object.values(categoryLandingIds).map(String),
  ...Object.values(categorySlugIds).map(String),
])

export function isCanonicalBiliPath(family: BiliSiteFamily, pathname: string) {
  if (!pathname.startsWith('/')) return false

  switch (family) {
    case 'www': {
      const numericCategoryId = pathname.match(/^\/v\/(\d+)/)?.[1]
      if (numericCategoryId && nonCanonicalNumericCategoryIds.has(numericCategoryId)) return false
      return wwwPaths.some(pattern => pattern.test(pathname))
    }
    case 'live':
      return pathname === '/' || pathname === '/push' || /^\/[A-Za-z0-9_-]+\/?$/.test(pathname)
    case 'space':
      return spacePath.test(pathname)
    case 'app':
      return pathname === '/'
    case 'game':
      return pathname === '/platform'
    case 'manga':
      return pathname === '/'
    case 'music':
      return pathname === '/pc/music-center/'
    case 'show':
      return pathname === '/platform/home.html'
    case 'account':
      return pathname === '/big' || accountPath.test(pathname)
    case 'member':
      return memberPaths.some(pattern => pattern.test(pathname))
    case 'message':
      return /^\/(?:ai|at|config|love|reply|system|whisper(?:\/[0-9]+)?)\/?$/.test(pathname)
  }
}

export const biliCanonicalRouteFamilies = {
  www: ['/', '/anime/', '/anime/index', '/anime/timeline', '/video/{bvid}', '/read/home', '/read/cv{id}', '/dynamic', '/v/{category}', '/v/popular/all', '/v/popular/rank/{tab}', '/search?keyword={keyword}', '/account/history', '/blackboard/era/reward-activity-list-page.html', '/cheese/', '/blackboard/activity-5zJxM3spoS.html'],
  live: ['/', '/{roomId}', '/push'],
  space: ['/{mid}', '/{mid}/video', '/{mid}/dynamic', '/{mid}/favlist', '/{mid}/collections', '/{mid}/fans/follow', '/{mid}/fans/fans', '/{mid}/setting'],
  app: ['/'],
  game: ['/platform'],
  manga: ['/'],
  music: ['/pc/music-center/'],
  show: ['/platform/home.html'],
  account: ['/big', '/account/home', '/account/info', '/account/avatar', '/account/security', '/account/login-logs'],
  member: ['/platform/home', '/platform/upload/video/frame', '/platform/upload-manager/manuscript'],
  message: ['/whisper', '/whisper/{uid}', '/reply', '/at', '/love', '/system', '/ai', '/config'],
} as const satisfies Record<BiliSiteFamily, readonly string[]>
