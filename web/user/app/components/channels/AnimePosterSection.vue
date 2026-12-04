<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { AnimeVideo } from '@/composables/useAnimeChannel'

const props = withDefaults(defineProps<{
  title: string
  videos: AnimeVideo[]
  loading: boolean
  error: string
  ranked?: boolean
  moreHref?: string
}>(), { ranked: false, moreHref: '/anime/index' })
const emit = defineEmits<{ retry: [] }>()
const visibleVideos = computed(() => props.ranked ? props.videos.slice(0, 6) : props.videos.slice(0, 12))
const failedImages = ref(new Set<string>())
watch(() => props.loading, loading => {
  if (loading) failedImages.value = new Set()
})
function imageFailed(url: string) {
  failedImages.value = new Set([...failedImages.value, url])
}
</script>

<template>
  <section class="anime-poster-section" :aria-label="title" :aria-busy="loading">
    <header class="anime-section-header">
      <h2>
        <svg v-if="ranked" class="section-icon fire-icon" viewBox="0 0 34 34" aria-hidden="true"><path fill="#ffbc6a" d="M18 2c2 9-6 10-6 16 0 3 2 5 4 5-2-7 5-9 6-14 7 8 10 14 6 20-4 6-18 6-22-2C2 20 9 11 18 2Z" /><path fill="#f48d87" d="M18 16c-1 5-6 7-6 11 0 6 10 6 11 0 0-3-2-6-5-11Z" /><path stroke="#f0a661" stroke-width="1.6" d="M29 4v5m-2.5-2.5h5" /></svg>
        <svg v-else class="section-icon heart-icon" viewBox="0 0 34 34" aria-hidden="true"><path fill="#f5a1bd" d="M17 29 5 17C-3 7 11-1 17 9 23-1 37 7 29 17Z" /><path fill="#fff" opacity=".8" d="m16 12 2 5 5 1-4 3v5l-4-3-5 1 2-5-3-4 5 1Z" /></svg>
        {{ title }}
      </h2>
      <a class="section-more" :href="moreHref">查看全部<span aria-hidden="true">›</span></a>
    </header>

    <div v-if="error" class="section-status section-error" role="alert">
      <span>{{ error }}</span><button type="button" :disabled="loading" @click="emit('retry')">重新加载</button>
    </div>
    <div v-else-if="loading" class="sr-only" role="status">正在加载{{ title }}…</div>

    <div class="anime-poster-grid" :class="{ 'ranked-grid': ranked }">
      <article v-for="(video, index) in visibleVideos" :key="video.manuscriptId" class="poster-card">
        <a class="poster-cover" :href="video.href" :aria-label="`观看：${video.title}`">
          <img v-if="video.coverUrl && !failedImages.has(video.coverUrl)" :src="video.coverUrl" :alt="video.title" loading="lazy" @error="imageFailed(video.coverUrl)">
          <span v-else class="cover-unavailable">暂无封面</span>
        </a>
        <div class="poster-info">
          <span v-if="ranked" class="poster-rank" aria-label="排名">{{ index + 1 }}</span>
          <div class="poster-text">
            <a class="poster-title" :href="video.href" :title="video.title">{{ video.title }}</a>
            <p v-if="video.subtitle" class="poster-subtitle">{{ video.subtitle }}</p>
          </div>
        </div>
      </article>
      <template v-if="!visibleVideos.length">
        <div v-for="index in 6" :key="`placeholder-${index}`" class="poster-card poster-placeholder" aria-hidden="true">
          <div class="poster-cover" :class="{ 'is-loading': loading }"><span class="empty-cover-mark">◇</span></div>
          <div class="poster-info">
            <span v-if="ranked" class="poster-rank rank-placeholder" />
            <div class="poster-text"><span class="placeholder-title" /><span class="placeholder-subtitle" /></div>
          </div>
        </div>
      </template>
    </div>
    <div v-if="!loading && !error && !videos.length" class="section-status section-empty" role="status">
      <span>本站暂时还没有番剧内容，精彩故事敬请期待</span>
      <button type="button" @click="emit('retry')">刷新看看</button>
    </div>
  </section>
</template>

<style scoped>
.anime-poster-section { margin-top: 56px; }
.anime-section-header { display: flex; align-items: center; justify-content: space-between; height: 34px; }
.anime-section-header h2 { display: flex; align-items: center; gap: 6px; margin: 0; color: #18191c; font-size: 24px; line-height: 34px; font-weight: 600; }
.section-icon { flex: 0 0 34px; width: 34px; height: 34px; }
.section-more { display: inline-flex; align-items: center; gap: 4px; padding: 7px 9px 7px 11px; border: 1px solid #e3e5e7; border-radius: 6px; color: #18191c; font-size: 13px; line-height: 18px; text-decoration: none; }
.section-more:hover { background: #f6f7f8; }
.anime-poster-grid { display: grid; grid-template-columns: repeat(6,minmax(0,1fr)); gap: 24px 20px; margin-top: 20px; }
.ranked-grid { margin-top: 12px; }
.poster-card { min-width: 0; }
.poster-cover { position: relative; display: block; width: 100%; aspect-ratio: 1 / 1.4495; border-radius: 8px; overflow: hidden; background: #f1f2f3; color: #9499a0; text-decoration: none; }
.poster-cover img { display: block; width: 100%; height: 100%; object-fit: cover; transition: transform .2s; }
.poster-cover:hover img { transform: scale(1.035); }
.cover-unavailable, .empty-cover-mark { position: absolute; inset: 0; display: grid; place-items: center; font-size: 14px; }
.empty-cover-mark { color: #d9dce1; font-size: 70px; }
.poster-info { display: flex; min-width: 0; }
.poster-rank { flex: 0 0 44px; width: 44px; margin: 4px 12px 0 0; color: rgba(234,62,191,.3); font-family: Arial,sans-serif; font-size: 60px; line-height: 64px; font-weight: 900; text-align: center; font-style: italic; }
.poster-text { min-width: 0; flex: 1; margin-top: 10px; padding-right: 16px; }
.poster-title { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #18191c; font-size: 15px; line-height: 22px; font-weight: 500; text-decoration: none; }
.poster-title:hover { color: #00aeec; }
.poster-subtitle { margin: 4px 0 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: rgba(24,25,28,.5); font-size: 13px; line-height: 16px; }
.poster-placeholder .poster-cover { background: linear-gradient(145deg,#f3f4f6,#e9ecf1); }
.poster-placeholder:nth-child(3n + 2) .poster-cover { background: linear-gradient(145deg,#f6f1f5,#ece8ed); }
.poster-placeholder:nth-child(3n) .poster-cover { background: linear-gradient(145deg,#f0f5f5,#e7edef); }
.placeholder-title, .placeholder-subtitle { display: block; height: 12px; border-radius: 3px; background: #f1f2f3; width: 78%; margin-top: 5px; }
.placeholder-subtitle { width: 48%; height: 9px; margin-top: 10px; }
.rank-placeholder { height: 48px; width: 34px; flex-basis: 34px; margin-left: 5px; margin-right: 17px; border-radius: 5px; background: #fcf3fa; }
.section-status { display: flex; align-items: center; justify-content: center; gap: 16px; color: #9499a0; font-size: 14px; line-height: 22px; }
.section-empty { margin-top: 18px; }
.section-error { margin-top: 16px; color: #b95d76; }
.section-status button { padding: 5px 12px; border: 1px solid #e3e5e7; border-radius: 5px; background: #fff; color: #61666d; font: inherit; cursor: pointer; }
.section-status button:disabled { cursor: wait; opacity: .5; }
.is-loading { animation: anime-poster-pulse 1.4s ease-in-out infinite alternate; }
.sr-only { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
a:focus-visible, button:focus-visible { outline: 2px solid #00aeec; outline-offset: 3px; }
@keyframes anime-poster-pulse { to { opacity: .45; } }
@media (max-width: 1399.8px) {
  .anime-poster-grid { grid-template-columns: repeat(5,minmax(0,1fr)); }
  .ranked-grid .poster-card:nth-child(n + 6), .poster-placeholder:nth-child(n + 6) { display: none; }
}
@media (prefers-reduced-motion: reduce) { .is-loading { animation: none; } .poster-cover img { transition: none; } }
</style>
