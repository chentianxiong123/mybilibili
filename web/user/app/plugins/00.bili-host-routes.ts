import type { RouteRecordRaw } from 'vue-router'
import { biliFamilyForHostname, type BiliSiteFamily } from '@/utils/biliSiteRoutes'

type PageLoader = () => Promise<{ default: RouteRecordRaw['component'] }>

export default defineNuxtPlugin(async (nuxtApp) => {
  const router = nuxtApp.$router
  const rootDomain = String(useRuntimeConfig().public.siteRootDomain || 'localhost')
  const family = biliFamilyForHostname(useRequestURL().hostname, rootDomain)
  if (!family) return

  const removePath = (path: string) => {
    for (const route of router.getRoutes()) {
      if (route.path === path && route.name && router.hasRoute(route.name)) router.removeRoute(route.name)
    }
  }
  const removePrefix = (prefix: string) => {
    for (const route of router.getRoutes()) {
      if ((route.path === prefix || route.path.startsWith(prefix + '/')) && route.name && router.hasRoute(route.name)) {
        router.removeRoute(route.name)
      }
    }
  }

  const addRoute = (path: string, name: string, component: PageLoader, meta: Record<string, unknown> = {}) => {
    if (router.hasRoute(name)) router.removeRoute(name)
    router.addRoute({ path, name, component: component as RouteRecordRaw['component'], meta })
  }

  const replaceRoot = (familyName: BiliSiteFamily, component: PageLoader, meta: Record<string, unknown> = {}) => {
    removePath('/')
    addRoute('/', 'bili-' + familyName + '-root', component, meta)
  }

  if (family !== 'www') removePath('/')
  removePrefix('/message')

  if (family === 'live') {
    replaceRoot('live', () => import('../pages/live/index.vue'), { layout: 'simple' })
    addRoute('/:roomId', 'bili-live-room', () => import('../pages/live/[roomId].vue'), { layout: 'simple' })
    addRoute('/push', 'bili-live-push', () => import('../pages/live/push.vue'), { layout: 'simple' })
  }

  if (family === 'space') {
    router.addRoute({
      path: '/:uid',
      name: 'bili-space-profile',
      component: () => import('../pages/space/[uid].vue'),
      children: [
        { path: '', name: 'bili-space-index', component: () => import('../pages/space/[uid]/index.vue') },
        { path: 'article', name: 'bili-space-article', component: () => import('../pages/space/[uid]/article.vue') },
        { path: 'collections', name: 'bili-space-collections', component: () => import('../pages/space/[uid]/collections.vue') },
        { path: 'dynamic', name: 'bili-space-dynamic', component: () => import('../pages/space/[uid]/dynamic.vue') },
        { path: 'fans/fans', name: 'bili-space-fans', component: () => import('../pages/space/[uid]/fans/fans.vue') },
        { path: 'fans/follow', name: 'bili-space-following', component: () => import('../pages/space/[uid]/fans/follow.vue') },
        { path: 'favlist', name: 'bili-space-favlist', component: () => import('../pages/space/[uid]/favlist.vue') },
        { path: 'setting', name: 'bili-space-setting', component: () => import('../pages/space/[uid]/setting.vue') },
        { path: 'video', name: 'bili-space-video', component: () => import('../pages/space/[uid]/video.vue') },
      ],
    })
  }

  if (family === 'app') replaceRoot('app', () => import('../pages/download.vue'))
  if (family === 'manga') replaceRoot('manga', () => import('../pages/manga/index.vue'))

  if (family === 'game') {
    removePath('/platform')
    addRoute('/platform', 'bili-game-platform', () => import('../pages/game/index.vue'))
  }

  if (family === 'show') {
    addRoute('/platform/home.html', 'bili-show-home', () => import('../pages/mall/index.vue'))
  }

  if (family === 'www') {
    addRoute('/blackboard/era/reward-activity-list-page.html', 'bili-activities', () => import('../views/web/ActivityCenterView.vue'))
    addRoute('/cheese/', 'bili-classroom', () => import('../views/web/ClassroomView.vue'))
    addRoute('/blackboard/activity-5zJxM3spoS.html', 'bili-community', () => import('../views/web/CommunityCenterView.vue'))
    removePath('/match/home')
    removePath('/history')
    addRoute('/match/home', 'bili-match-home', () => import('../pages/match/home.vue'))
    addRoute('/account/history', 'bili-account-history', () => import('../pages/history.vue'), { layout: 'simple' })
  }

  if (family === 'music') {
    addRoute('/pc/music-center/', 'bili-music-center', () => import('../views/web/MusicCenterView.vue'))
  }

  if (family === 'account') {
    addRoute('/big', 'bili-vip-center', () => import('../views/web/VipCenterView.vue'))
    removePath('/account')
    router.addRoute({
      path: '/account',
      name: 'bili-account-center',
      component: () => import('../pages/account-center.vue'),
      children: [
        { path: 'home', name: 'bili-account-home', component: () => import('../pages/account-center/home.vue') },
        { path: 'info', name: 'bili-account-info', component: () => import('../pages/account-center/info.vue') },
        { path: 'avatar', name: 'bili-account-avatar', component: () => import('../pages/account-center/avatar.vue') },
        { path: 'security', name: 'bili-account-security', component: () => import('../pages/account-center/security.vue') },
        { path: 'login-logs', name: 'bili-account-login-logs', component: () => import('../pages/account-center/login-logs.vue') },
      ],
    })
  }

  if (family === 'message') {
    router.addRoute({
      path: '/',
      name: 'bili-message-root',
      component: () => import('../pages/message.vue'),
      meta: { layout: 'simple' },
      children: [
        { path: 'ai', name: 'bili-message-ai', component: () => import('../pages/message/ai.vue') },
        { path: 'at', name: 'bili-message-at', component: () => import('../pages/message/at.vue') },
        { path: 'config', name: 'bili-message-config', component: () => import('../pages/message/config.vue') },
        { path: 'love', name: 'bili-message-love', component: () => import('../pages/message/love.vue') },
        { path: 'reply', name: 'bili-message-reply', component: () => import('../pages/message/reply.vue') },
        { path: 'system', name: 'bili-message-system', component: () => import('../pages/message/system.vue') },
        {
          path: 'whisper',
          name: 'bili-message-whisper',
          component: () => import('../pages/message/whisper.vue'),
          children: [
            { path: '', name: 'bili-message-whisper-index', component: () => import('../pages/message/whisper/index.vue') },
            { path: ':mid(\\d+)', name: 'bili-message-whisper-chat', component: () => import('../pages/message/whisper/[mid].vue') },
          ],
        },
      ],
    })
  }

  await router.replace(router.currentRoute.value.fullPath)
})
