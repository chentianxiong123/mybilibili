export const legacyProfileTabPaths = {
  home: '',
  dynamic: '/dynamic',
  submissions: '/video',
  collections: '/collections',
  favorites: '/favlist',
  following: '/fans/follow',
  followers: '/fans/fans',
  settings: '/setting',
  search: '/video',
  interests: '',
} as const

export type LegacyProfileTab = keyof typeof legacyProfileTabPaths

export const legacyPersonalCenterPaths = {
  home: '/account-center/home',
  info: '/account-center/info',
  avatar: '/account-center/avatar',
  'login-logs': '/account-center/login-logs',
} as const

export type LegacyPersonalCenterTab = keyof typeof legacyPersonalCenterPaths

export function userSpacePath(userId: string | number, tab?: LegacyProfileTab | string) {
  const base = `/space/${encodeURIComponent(String(userId))}`
  if (!tab) return base
  const suffix = legacyProfileTabPaths[tab as LegacyProfileTab] ?? ''
  return `${base}${suffix}`
}

export function legacyProfileRedirect(userId: string | number, tab?: LegacyProfileTab | string) {
  return userSpacePath(userId, tab)
}

export function legacyPersonalCenterRedirect(tab: LegacyPersonalCenterTab | string) {
  return legacyPersonalCenterPaths[tab as LegacyPersonalCenterTab] ?? '/account-center/home'
}
