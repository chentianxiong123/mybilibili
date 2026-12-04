<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { AnimeVideo } from '@/composables/useAnimeChannel'

const props = defineProps<{
  videos: AnimeVideo[]
  selectedIndex: number
  loading: boolean
  error: string
}>()
const emit = defineEmits<{ select: [index: number]; retry: [] }>()
const selected = computed(() => props.videos[props.selectedIndex] || null)
const failedImages = ref(new Set<string>())
watch(() => props.loading, loading => {
  if (loading) failedImages.value = new Set()
})
function imageFailed(url: string) {
  failedImages.value = new Set([...failedImages.value, url])
}
</script>

<template>
  <section class="anime-feature" aria-label="新热推荐" :aria-busy="loading">
    <header class="anime-section-header">
      <h2><svg class="section-icon" viewBox="0 0 34 34" aria-hidden="true"><rect x="4" y="7" width="25" height="23" rx="6" fill="#87c8f5" /><path d="m12 2 5 6 5-6" fill="none" stroke="#87c8f5" stroke-width="3" stroke-linecap="round" /><path d="m14 14 8 5-8 5Z" fill="#fff" /></svg>新热推荐</h2>
      <a class="section-more" href="/anime/index?order=update">查看全部<span aria-hidden="true">›</span></a>
    </header>

    <div v-if="error && selected" class="feature-refresh-error" role="alert">
      <span>{{ error }}</span><button type="button" :disabled="loading" @click="emit('retry')">重新加载</button>
    </div>
    <div class="feature-layout">
      <div class="feature-stage" :class="{ 'is-loading': loading && !selected }">
        <template v-if="selected">
          <img v-if="selected.coverUrl && !failedImages.has(selected.coverUrl)" :src="selected.coverUrl" :alt="selected.title" loading="lazy" @error="imageFailed(selected.coverUrl)">
          <span v-else class="stage-mark" aria-hidden="true">◇</span>
          <a class="feature-watch" :href="selected.href"><span aria-hidden="true">▶</span>观看视频</a>
          <p class="feature-stage-title">{{ selected.title }}</p>
        </template>
        <div v-else class="feature-stage-empty" :role="error ? 'alert' : 'status'">
          <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true"><rect x="8" y="14" width="48" height="37" rx="8" fill="none" stroke="currentColor" stroke-width="2" /><path d="m25 24 17 9-17 9Z" fill="currentColor" /></svg>
          <span>{{ loading ? '正在寻找本站新热番剧…' : error || '新故事即将上线' }}</span>
          <button v-if="!loading" type="button" @click="emit('retry')">{{ error ? '重新加载' : '刷新看看' }}</button>
        </div>
      </div>
      <div class="feature-detail">
        <template v-if="selected">
          <p class="feature-kicker">本站番剧 · 新热推荐</p>
          <a class="feature-title" :href="selected.href">{{ selected.title }}</a>
          <p v-if="selected.subtitle" class="feature-subtitle">{{ selected.subtitle }}</p>
          <p class="feature-description">{{ selected.description || '这份精彩值得慢慢发现，点击观看完整内容。' }}</p>
          <a class="feature-detail-watch" :href="selected.href"><span aria-hidden="true">▶</span>立即观看</a>
          <div v-if="videos.length > 1" class="feature-choices" aria-label="选择新热推荐">
            <button
              v-for="(video, index) in videos"
              :key="video.manuscriptId"
              type="button"
              :class="{ 'is-selected': index === selectedIndex }"
              :aria-pressed="index === selectedIndex"
              @click="emit('select', index)"
            >{{ video.title }}</button>
          </div>
        </template>
        <template v-else>
          <p class="feature-kicker">本站番剧 · 新热推荐</p>
          <h3>{{ loading ? '好故事正在路上' : '期待下一次相遇' }}</h3>
          <p class="feature-description">本站番剧内容将在这里展示。你可以先浏览番剧索引，发现感兴趣的类型与作品。</p>
          <a class="feature-detail-watch" href="/anime/index">浏览番剧索引<span aria-hidden="true">›</span></a>
          <div class="feature-empty-lines" aria-hidden="true"><span /><span /><span /></div>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.anime-feature { margin-top: 56px; }
.anime-section-header { display: flex; justify-content: space-between; align-items: center; height: 34px; }
.anime-section-header h2 { display: flex; align-items: center; gap: 6px; margin: 0; color: #18191c; font-size: 24px; line-height: 34px; font-weight: 600; }
.section-icon { width: 34px; height: 34px; }
.section-more { display: inline-flex; align-items: center; gap: 4px; padding: 7px 9px 7px 11px; border: 1px solid #e3e5e7; border-radius: 6px; font-size: 13px; line-height: 18px; color: #18191c; text-decoration: none; }
.section-more:hover { background: #f6f7f8; }
.feature-refresh-error { display: flex; align-items: center; gap: 14px; margin-top: 16px; color: #b95d76; font-size: 14px; }
.feature-refresh-error button { padding: 5px 12px; border: 1px solid #e3e5e7; border-radius: 5px; background: #fff; color: #61666d; font: inherit; cursor: pointer; }
.feature-layout { display: grid; grid-template-columns: minmax(0,2fr) minmax(0,1fr); gap: 28px; margin-top: 20px; }
.feature-stage { position: relative; aspect-ratio: 16 / 9; overflow: hidden; border-radius: 10px; background: linear-gradient(130deg,#e5e9f0,#d8dfe8 65%,#ddd6e2); }
.feature-stage > img { width: 100%; height: 100%; object-fit: cover; }
.feature-stage::after { content: ''; position: absolute; inset: 50% 0 0; background: linear-gradient(transparent,rgba(25,28,39,.55)); pointer-events: none; }
.feature-stage-empty { position: absolute; z-index: 1; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 14px; color: #7a8496; font-size: 15px; }
.feature-stage-empty button { border: 1px solid rgba(122,132,150,.4); border-radius: 6px; padding: 6px 15px; background: rgba(255,255,255,.65); color: #616b7d; font: inherit; cursor: pointer; }
.stage-mark { position: absolute; inset: 0; display: grid; place-items: center; color: #bac2d0; font-size: 100px; }
.feature-watch { position: absolute; z-index: 1; top: 50%; left: 50%; transform: translate(-50%,-50%); display: inline-flex; gap: 12px; align-items: center; padding: 13px 25px; border: 1px solid rgba(255,255,255,.7); border-radius: 28px; background: rgba(0,0,0,.32); color: #fff; font-size: 16px; text-decoration: none; backdrop-filter: blur(8px); }
.feature-watch span { font-size: 20px; }
.feature-stage-title { position: absolute; z-index: 1; bottom: 20px; left: 24px; right: 24px; margin: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #fff; font-size: 20px; line-height: 28px; }
.feature-detail { min-width: 0; padding: 20px 12px 12px 0; }
.feature-kicker { color: #9499a0; font-size: 13px; line-height: 20px; margin: 0 0 14px; }
.feature-title, .feature-detail h3 { display: block; margin: 0; color: #18191c; font-size: 24px; line-height: 34px; font-weight: 600; text-decoration: none; }
.feature-title:hover { color: #00aeec; }
.feature-subtitle { margin: 10px 0 0; color: #9499a0; font-size: 13px; line-height: 20px; }
.feature-description { display: -webkit-box; -webkit-line-clamp: 4; -webkit-box-orient: vertical; overflow: hidden; margin: 20px 0; color: #61666d; font-size: 14px; line-height: 24px; }
.feature-detail-watch { display: inline-flex; align-items: center; justify-content: center; gap: 8px; min-height: 40px; padding: 8px 22px; border-radius: 6px; background: #ff6699; color: #fff; font-size: 14px; line-height: 22px; text-decoration: none; }
.feature-detail-watch:hover { background: #ff85ad; }
.feature-choices { margin-top: 24px; display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 10px; }
.feature-choices button { padding: 10px 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: left; border: 1px solid #e3e5e7; border-radius: 6px; background: #fff; color: #61666d; font-size: 13px; line-height: 20px; cursor: pointer; }
.feature-choices .is-selected { color: #fb7299; border-color: #fb7299; background: #fff4f7; }
.feature-empty-lines { display: grid; gap: 15px; margin-top: 32px; }
.feature-empty-lines span { display: block; width: 90%; height: 10px; border-radius: 4px; background: #f5f6f7; }
.feature-empty-lines span:last-child { width: 58%; }
.is-loading { animation: anime-feature-pulse 1.5s ease-in-out infinite alternate; }
a:focus-visible, button:focus-visible { outline: 2px solid #00aeec; outline-offset: 3px; }
@keyframes anime-feature-pulse { to { opacity: .5; } }
@media (max-width: 1399.8px) { .feature-layout { gap: 20px; } .feature-detail { padding-top: 8px; } .feature-title, .feature-detail h3 { font-size: 21px; line-height: 30px; } .feature-description { -webkit-line-clamp: 3; margin-block: 14px; } }
@media (prefers-reduced-motion: reduce) { .is-loading { animation: none; } }
</style>
