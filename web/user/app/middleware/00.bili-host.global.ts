import { biliFamilyForHostname, isCanonicalBiliPath } from '@/utils/biliSiteRoutes'

export default defineNuxtRouteMiddleware((to) => {
  const rootDomain = String(useRuntimeConfig().public.siteRootDomain || 'localhost')
  const hostname = import.meta.server ? useRequestURL().hostname : window.location.hostname
  const family = biliFamilyForHostname(hostname, rootDomain)

  if (!family || !isCanonicalBiliPath(family, to.path)) {
    throw createError({ statusCode: 404, statusMessage: 'Not Found', fatal: true })
  }
})
