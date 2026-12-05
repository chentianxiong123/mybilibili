<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import TopBackground from '@/layouts/components/TopBackground.vue'
import { videoApi } from '@/api/client'
import { normalizeVideoCard, formatDuration } from '@/utils/videoCard'
import { handleNum } from '@/shared/utils/utils'

const props = withDefaults(defineProps<{ tab?: string }>(), { tab: 'all' })
const { $biliSiteHref } = useNuxtApp()
const fixedHeader = ref(false)
const videos = ref<NonNullable<ReturnType<typeof normalizeVideoCard>>[]>([])
const loading = ref(false)
const error = ref('')
const offset = ref(0)
const exhausted = ref(false)
const supported = computed(() => props.tab === 'all' || props.tab === 'rank')
const tabs = [
  { id: 'all', title: '综合热门', path: '/v/popular/all', icon: 'M12 3c2 4-2 5-2 8 0 1 1 2 2 2 0-3 3-4 4-6 5 5 6 11 1 14-5 3-12-1-11-6 0-4 3-8 6-12Z', color: '#ff6d72' },
  { id: 'weekly', title: '每周必看', path: '/v/popular/weekly', icon: 'M5 5h14v15H5zM8 2v6m8-6v6M5 10h14m-10 4h2m3 0h2m-7 3h2', color: '#ffd347' },
  { id: 'history', title: '入站必刷', path: '/v/popular/history', icon: 'm7 2 5 6 5-6M7 2h10M12 8a6 6 0 1 0 0 12 6 6 0 0 0 0-12Zm0 3 1 2 2 .5-1.5 1.5.5 2-2-1-2 1 .5-2L9 13.5l2-.5Z', color: '#f39800' },
  { id: 'rank', title: '排行榜', path: '/v/popular/rank/all', icon: 'M5 10v10m7-16v16m7-13v13', color: '#ff739e' },
]
const description = computed(() => props.tab === 'rank' ? '本站热度排行，综合播放、点赞、投币、收藏、评论和分享排序' : '各个领域中新奇好玩的优质内容都在这里~')
let requestVersion = 0
function onScroll() { fixedHeader.value = window.scrollY >= 64 }
async function load(reset = false) {
  if (!supported.value) return
  if (loading.value && !reset) return
  const version = ++requestVersion
  if (reset) { offset.value = 0; videos.value = []; exhausted.value = false }
  loading.value = true
  error.value = ''
  try {
    const res = await videoApi.getHotVideos(offset.value)
    if (version !== requestVersion) return
    if (res?.code !== 200 || !Array.isArray(res.data)) throw new Error('invalid feed')
    const incoming = res.data.map(normalizeVideoCard).filter(Boolean)
    const seen = new Set(videos.value.map(video => video.manuscriptId))
    videos.value.push(...incoming.filter(video => !seen.has(video.manuscriptId)))
    offset.value += res.data.length
    exhausted.value = res.data.length < 20
  } catch {
    if (version === requestVersion) error.value = '热门内容加载失败，请重试'
  } finally {
    if (version === requestVersion) loading.value = false
  }
}
watch(() => props.tab, () => {
  requestVersion++
  videos.value = []
  error.value = ''
  loading.value = false
  exhausted.value = false
  offset.value = 0
  if (supported.value) void load(true)
})
onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  void load(true)
})
onBeforeUnmount(() => { requestVersion++; window.removeEventListener('scroll', onScroll) })
useHead(() => ({ title: (tabs.find(tab => tab.id === props.tab)?.title || '热门') + ' - mybilibili' }))
</script>

<template>
  <div class="popular-page">
    <HeaderBar :is-fix-header-bar="fixedHeader" :full-navigation="true" />
    <div class="popular-banner">
      <TopBackground />
      <a :href="$biliSiteHref('www', '/')" class="banner-logo" aria-label="首页"><img src="@/assets/site/img/logo-white.png" alt="mybilibili" /></a>
    </div>
    <main class="popular-container">
      <nav class="popular-navigation" aria-label="热门频道">
        <NuxtLink v-for="tab in tabs" :key="tab.id" :to="tab.path" :class="{ active: tab.id === props.tab }" :aria-current="tab.id === props.tab ? 'page' : undefined">
          <span class="tab-icon" :style="{ background: tab.color }"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="tab.icon" /></svg></span>{{ tab.title }}
        </NuxtLink>
        <a :href="$biliSiteHref('music', '/pc/music-center/')"><span class="tab-icon music-icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M5 13v5m4-9v9m4-13v13m4-9v9m4-5v5" /></svg></span>全站音乐榜</a>
      </nav>
      <div class="popular-description"><span>{{ description }}</span><span v-if="supported" class="ranking-rule" title="播放×1、点赞×5、投币×10、收藏×3、评论×2、分享×4">ⓘ 本站热度规则</span></div>
      <div v-if="!supported" class="popular-empty" role="status">{{ props.tab === 'weekly' ? '暂无每周必看内容' : '暂无入站必刷内容' }}</div>
      <div v-else-if="loading && !videos.length" class="popular-empty" role="status">加载中…</div>
      <div v-else-if="!videos.length && !error" class="popular-empty" role="status">暂无热门视频</div>
      <div v-if="supported && videos.length" class="popular-list">
        <article v-for="(video, index) in videos" :key="video.manuscriptId" class="popular-card">
          <span v-if="props.tab === 'rank'" class="rank-number">{{ index + 1 }}</span>
          <a class="popular-cover" :href="$biliSiteHref('www', '/video/' + video.id)" target="_blank" rel="noopener">
            <img :src="video.coverUrl" :alt="video.title" loading="lazy" />
            <span class="duration">{{ formatDuration(video.durationSeconds || video.duration) }}</span>
          </a>
          <div class="popular-info">
            <a class="popular-title" :href="$biliSiteHref('www', '/video/' + video.id)" :title="video.title" target="_blank" rel="noopener">{{ video.title }}</a>
            <div class="popular-meta">
              <a v-if="video.uploader?.id" class="popular-uploader" :href="$biliSiteHref('space', '/' + video.uploader.id)" target="_blank" rel="noopener"><span class="up-icon">UP</span>{{ video.uploader.name || video.uploader.nickname }}</a>
              <div class="popular-stats"><span><i class="iconfont icon-bofangshu" aria-hidden="true" />{{ handleNum(video.viewCount) }}</span><span><i class="iconfont icon-danmushu" aria-hidden="true" />{{ handleNum(video.manuscript.danmakuCount || 0) }}</span></div>
            </div>
          </div>
        </article>
      </div>
      <div v-if="error" class="popular-error" role="alert">{{ error }} <button type="button" @click="load()">重试</button></div>
      <div v-else-if="supported && videos.length" class="popular-more"><button v-if="!exhausted" type="button" :disabled="loading" @click="load()">{{ loading ? '加载中…' : '查看更多' }}</button><span v-else>已加载全部</span></div>
    </main>
  </div>
</template>

<style scoped>
.popular-page { min-height: 100vh; max-width: 2560px; margin: 0 auto; background: #fff; }
.popular-banner { position: relative; height: 155px; }
.popular-banner :deep(.top-background) { height: 100%; padding: 0; }
.popular-banner :deep(.gradient-overlay) { background: linear-gradient(#0003, transparent); }
.banner-logo { position: absolute; left: max(calc((100% - 1286px) / 2 + 20px), 40px); bottom: 25px; }
.banner-logo img { display: block; width: 100px; height: auto; }
.popular-container { width: 1286px; margin: 0 auto; padding-bottom: 60px; }
.popular-navigation { display: flex; gap: 45px; height: 84px; border-bottom: 1px solid #e3e5e7; }
.popular-navigation a { position: relative; display: flex; align-items: center; gap: 10px; color: #18191c; font-size: 16px; white-space: nowrap; text-decoration: none; }
.popular-navigation a.active::after { content: ''; position: absolute; bottom: -1px; left: 0; right: 0; height: 2px; background: #00aeec; }
.popular-navigation a:hover { color: #00aeec; }
.tab-icon { display: flex; align-items: center; justify-content: center; width: 36px; height: 36px; border-radius: 50%; color: #fff; }
.tab-icon svg { width: 22px; height: 22px; }
.music-icon { background: #3996ff; }
.popular-description { height: 71px; display: flex; align-items: flex-start; padding-top: 22px; justify-content: space-between; color: #61666d; font-size: 14px; }
.ranking-rule { white-space: nowrap; margin-left: 20px; cursor: help; }
.popular-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 10px; row-gap: 40px; }
.popular-card { display: flex; position: relative; height: 116px; min-width: 0; }
.popular-cover { display: block; position: relative; flex: 0 0 206px; height: 116px; overflow: hidden; border-radius: 2px; background: #f1f2f3; }
.popular-cover img { width: 100%; height: 100%; object-fit: cover; }
.duration { position: absolute; bottom: 4px; right: 4px; padding: 0 3px; border-radius: 2px; color: white; background: #0009; font-size: 12px; line-height: 18px; opacity: 0; }
.popular-cover:hover .duration { opacity: 1; }
.popular-info { display: flex; flex: 1; flex-direction: column; min-width: 0; padding: 0 16px 0 12px; }
.popular-title { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; color: #18191c; font-size: 14px; line-height: 20px; font-weight: 600; text-decoration: none; }
.popular-title:hover { color: #00aeec; }
.popular-meta { margin-top: auto; font-size: 12px; line-height: 20px; color: #9499a0; }
.popular-uploader { display: flex; gap: 5px; align-items: center; color: inherit; text-decoration: none; }
.popular-uploader:hover { color: #00aeec; }
.up-icon { border: 1px solid currentColor; border-radius: 2px; font-size: 8px; line-height: 10px; }
.popular-stats { display: flex; gap: 14px; }
.popular-stats span { display: flex; align-items: center; gap: 5px; }
.rank-number { position: absolute; top: 0; left: 0; z-index: 1; background: #fb7299; color: white; padding: 3px 8px; }
.popular-empty { padding: 80px 0 140px; color: #9499a0; text-align: center; }
.popular-error, .popular-more { text-align: center; padding: 30px 0; color: #9499a0; }
.popular-error button, .popular-more button { padding: 8px 24px; border-radius: 4px; border: 1px solid #e3e5e7; background: white; color: #61666d; cursor: pointer; }
.popular-more button:disabled { cursor: wait; opacity: .6; }
@media (min-width: 1700px) { .popular-banner { height: 180px; } }
@media (max-width: 1300px) { .popular-container { width: 1070px; } }
@media (max-width: 1139.9px) { .popular-container { margin-left: 0; margin-right: 0; } }
</style>
