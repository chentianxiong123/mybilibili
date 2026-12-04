import type { BiliSiteFamily } from '@/utils/biliSiteRoutes'
import { biliSiteHref } from '@/utils/biliSiteRoutes'

type SiteLinkBuilder = (family: BiliSiteFamily, pathname: string) => string
type SiteNavigator = (family: BiliSiteFamily, pathname: string, target?: '_self' | '_blank') => void

declare module '#app' {
  interface NuxtApp {
    $biliSiteHref: SiteLinkBuilder
    $biliSiteNavigate: SiteNavigator
  }
}

declare module 'vue' {
  interface ComponentCustomProperties {
    $biliSiteHref: SiteLinkBuilder
    $biliSiteNavigate: SiteNavigator
  }
}

export default defineNuxtPlugin(() => {
  const rootDomain = String(useRuntimeConfig().public.siteRootDomain || 'localhost')
  const requestUrl = useRequestURL()
  const protocol = import.meta.client ? window.location.protocol : requestUrl.protocol
  const port = import.meta.client ? window.location.port : requestUrl.port
  const href: SiteLinkBuilder = (family, pathname) => biliSiteHref(family, pathname, rootDomain, protocol, port)
  const navigate: SiteNavigator = (family, pathname, target = '_self') => {
    const url = href(family, pathname)
    if (target === '_blank') window.open(url, '_blank', 'noopener,noreferrer')
    else window.location.assign(url)
  }
  return { provide: { biliSiteHref: href, biliSiteNavigate: navigate } }
})
