import { getCurrentUserId } from '@/utils/auth'
import { legacyProfileRedirect, type LegacyProfileTab } from '@/utils/routeAliases'

export default defineNuxtRouteMiddleware((to) => {
  const uid = getCurrentUserId()
  const tab = to.path.split('/').filter(Boolean)[1] as LegacyProfileTab | undefined
  return navigateTo(uid ? legacyProfileRedirect(uid, tab) : '/space', { replace: true })
})
