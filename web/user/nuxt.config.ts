// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
  ssr: false,
  modules: ['@element-plus/nuxt', '@pinia/nuxt'],
  css: ['~/assets/site/css/base.css', '~/assets/site/css/message-center.css', '~/assets/site/css/artplayer-overrides.css', '@mybilibili/ui',
    'element-plus/es/components/message-box/style/css',
    'element-plus/es/components/notification/style/css',
    'element-plus/es/components/loading/style/css'],
  app: {
    head: {
      htmlAttrs: { lang: 'zh-CN' },
      title: '哔哩哔哩',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1.0' },
        { name: 'referrer', content: 'no-referrer' }
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/vite.svg' },
        { rel: 'stylesheet', href: 'https://at.alicdn.com/t/c/font_4179759_9hwhc7qk0zc.css' }
      ]
    }
  },
  devServer: {
    host: '0.0.0.0',
    port: 3200,
  },
  runtimeConfig: {
    public: {
      // Set to the root of the one domain used for all Bilibili-style service hosts.
      // Nested .localhost hosts resolve to loopback and allow a parent-domain session cookie.
      siteRootDomain: 'bili.localhost',
    },
  },
  components: false,
  routeRules: {
    '/': { ssr: false },
    '/message/**': { ssr: false },
    '/dynamic/**': { ssr: false },
    '/login': { ssr: false },
    '/account/history': { ssr: false },
  },
  vite: {
    css: {
      preprocessorOptions: {
        scss: {
          api: 'modern-compiler',
          silenceDeprecations: ['legacy-js-api', 'import']
        } as any
      }
    }
  }
})
