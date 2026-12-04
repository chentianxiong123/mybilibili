<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { AnimeBanner } from '@/composables/useAnimeChannel'

const props = defineProps<{
  banners: AnimeBanner[]
  selectedIndex: number
  loading: boolean
  error: string
}>()
const emit = defineEmits<{
  select: [index: number]
  retry: []
}>()
const selected = computed(() => props.banners[props.selectedIndex] || null)
const failedImages = ref(new Set<string>())
watch(() => props.loading, loading => {
  if (loading) failedImages.value = new Set()
})
function imageFailed(url: string) {
  failedImages.value = new Set([...failedImages.value, url])
}
function selectNext(direction: number) {
  if (props.banners.length) emit('select', (props.selectedIndex + direction + props.banners.length) % props.banners.length)
}
</script>

<template>
  <section class="anime-hero" aria-label="番剧频道推荐" :aria-busy="loading">
    <div class="hero-art" aria-hidden="true"><span /><span /><span /></div>
    <img
      v-if="selected && !failedImages.has(selected.imageUrl)"
      :key="selected.imageUrl"
      class="hero-image"
      :src="selected.imageUrl"
      alt=""
      fetchpriority="high"
      @error="imageFailed(selected.imageUrl)"
    >
    <div class="hero-shade" aria-hidden="true" />
    <div class="hero-bottom-fade" aria-hidden="true" />
    <div v-if="selected && error" class="hero-refresh-error" role="alert">
      <span>{{ error }}</span><button type="button" @click="emit('retry')">重新加载</button>
    </div>

    <div class="hero-heading anime-wrapper">
      <div class="hero-title-block">
        <p class="hero-eyebrow">MYBILI · 番剧频道</p>
        <h1>{{ selected?.title || '在这里，遇见好故事' }}</h1>
        <p v-if="!selected" class="hero-intro">发现本站番剧，收藏你的每一份热爱</p>
      </div>
      <a v-if="selected" class="hero-open" :href="selected.href">
        <span class="hero-play" aria-hidden="true">▶</span>
        <span>{{ selected.title }}</span>
        <span class="hero-open-caption">立即查看</span>
      </a>
      <div v-else class="hero-status" :role="error ? 'alert' : 'status'">
        <span>{{ loading ? '正在加载频道推荐…' : error || '本期推荐即将与大家见面' }}</span>
        <button v-if="!loading" type="button" @click="emit('retry')">{{ error ? '重新加载' : '刷新推荐' }}</button>
      </div>
    </div>

    <div
      v-if="banners.length"
      class="hero-thumbnails anime-wrapper"
      aria-label="选择推荐横幅"
      @keydown.left.prevent="selectNext(-1)"
      @keydown.right.prevent="selectNext(1)"
    >
      <button
        v-for="(banner, index) in banners"
        :key="banner.id"
        type="button"
        class="hero-thumbnail"
        :class="{ 'is-selected': index === selectedIndex }"
        :aria-label="`查看推荐：${banner.title}`"
        :aria-pressed="index === selectedIndex"
        @click="emit('select', index)"
      >
        <img v-if="!failedImages.has(banner.imageUrl)" :src="banner.imageUrl" alt="" @error="imageFailed(banner.imageUrl)">
        <span class="thumbnail-title">{{ banner.title }}</span>
      </button>
    </div>
    <div v-else class="hero-thumbnails hero-thumbnail-placeholders anime-wrapper" aria-hidden="true">
      <div v-for="index in 7" :key="index" class="hero-thumbnail placeholder" :class="{ 'is-loading': loading }">
        <span class="placeholder-orbit" />
        <span class="placeholder-line" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.anime-hero {
  position: relative;
  width: 100%;
  aspect-ratio: 3 / 1;
  min-height: 440px;
  isolation: isolate;
  background: #363c53;
}
.hero-art, .hero-image, .hero-shade, .hero-bottom-fade { position: absolute; inset: 0; width: 100%; height: 100%; }
.hero-art { overflow: hidden; background: radial-gradient(ellipse at 75% 30%, #937fa3 0%, #4a566c 34%, #252e45 73%); }
.hero-art span { position: absolute; border: 1px solid rgba(255,255,255,.12); border-radius: 50%; transform: rotate(-25deg); }
.hero-art span:nth-child(1) { width: 72%; height: 150%; top: -50%; left: 45%; }
.hero-art span:nth-child(2) { width: 66%; height: 135%; top: -25%; left: 50%; }
.hero-art span:nth-child(3) { width: 52%; height: 105%; top: -10%; left: 57%; background: linear-gradient(120deg, transparent, rgba(234,176,206,.12)); }
.hero-image { object-fit: cover; }
.hero-shade { background: linear-gradient(180deg, rgba(0,0,0,.26), transparent 25%), linear-gradient(90deg, rgba(15,19,29,.48), transparent 65%); }
.hero-bottom-fade { top: auto; height: 37%; background: linear-gradient(180deg, rgba(255,255,255,0), #fff); }
.hero-heading { position: absolute; left: 0; right: 0; bottom: 139px; height: 161px; display: flex; align-items: center; justify-content: space-between; gap: 40px; color: #fff; }
.hero-title-block { max-width: 56%; text-shadow: 0 2px 12px rgba(0,0,0,.35); }
.hero-eyebrow { margin: 0 0 10px; font-size: 13px; letter-spacing: 3px; opacity: .85; }
.hero-title-block h1 { margin: 0; font-size: 38px; line-height: 1.35; font-weight: 600; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.hero-intro { margin: 14px 0 0; font-size: 15px; }
.hero-open { display: flex; align-items: center; gap: 9px; align-self: flex-end; margin-bottom: 0; max-width: 46%; height: 46px; padding-right: 24px; border-radius: 25px; color: #fff; background: rgba(47,23,41,.68); font-size: 16px; text-decoration: none; white-space: nowrap; }
.hero-open > span:nth-child(2) { overflow: hidden; text-overflow: ellipsis; }
.hero-play { display: grid; place-items: center; flex: 0 0 44px; height: 44px; border-radius: 50%; background: #e84c92; font-size: 17px; }
.hero-open-caption { margin-left: 14px; font-size: 13px; }
.hero-status { align-self: flex-end; display: flex; align-items: center; gap: 14px; margin-bottom: 4px; font-size: 14px; color: #3d4050; }
.hero-status button, .hero-refresh-error button { padding: 7px 13px; border: 1px solid rgba(255,255,255,.8); border-radius: 6px; background: rgba(255,255,255,.72); color: #484355; font: inherit; cursor: pointer; }
.hero-refresh-error { position: absolute; top: 74px; right: 24px; display: flex; align-items: center; gap: 14px; padding: 8px 14px; border-radius: 6px; background: rgba(255,255,255,.88); color: #a14c69; font-size: 14px; }
.hero-thumbnails { position: absolute; left: 0; right: 0; bottom: -8px; display: flex; gap: 14px; width: calc(var(--anime-wrapper-width) + 6px); max-width: 1786px; }
.hero-thumbnail { position: relative; flex: 0 0 calc((100% - 84px) / 7); min-width: 0; aspect-ratio: 16 / 9; border: 3px solid rgba(255,255,255,.64); border-radius: 11px; overflow: hidden; padding: 0; background: #576075; cursor: pointer; transition: transform .18s, box-shadow .18s, border-color .18s; }
.hero-thumbnail img { width: 100%; height: 100%; display: block; object-fit: cover; }
.hero-thumbnail::after { content: ''; position: absolute; inset: 30% 0 0; background: linear-gradient(transparent, rgba(0,0,0,.75)); }
.hero-thumbnail.is-selected { z-index: 1; border-color: #fff; box-shadow: 0 8px 24px rgba(0,0,0,.2); transform: scale(1.08); }
.thumbnail-title { position: absolute; z-index: 1; bottom: 5px; left: 7px; right: 7px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #fff; text-align: left; font-size: 14px; line-height: 21px; font-weight: 400; }
.hero-thumbnail.placeholder { cursor: default; background: linear-gradient(135deg, #c6cbd7, #8c97af); }
.hero-thumbnail.placeholder:nth-child(3n + 2) { background: linear-gradient(135deg, #d2c6d4, #a2a0bb); }
.hero-thumbnail.placeholder:nth-child(3n) { background: linear-gradient(135deg, #bbcfd0, #8badaf); }
.hero-thumbnail.placeholder::after { background: linear-gradient(transparent, rgba(36,43,62,.25)); }
.placeholder-orbit { position: absolute; width: 58%; height: 100%; right: -8%; top: -15%; border: 1px solid rgba(255,255,255,.23); border-radius: 50%; }
.placeholder-line { position: absolute; z-index: 1; left: 12px; bottom: 10px; width: 55%; height: 8px; border-radius: 4px; background: rgba(255,255,255,.38); }
.is-loading { animation: anime-hero-pulse 1.5s ease-in-out infinite alternate; }
button:focus-visible, a:focus-visible { outline: 3px solid #00aeec; outline-offset: 4px; }
@keyframes anime-hero-pulse { to { opacity: .5; } }
@media (max-width: 1399.8px) {
  .hero-thumbnail { flex-basis: calc((100% - 70px) / 6); }
  .hero-thumbnail:nth-child(n + 7) { display: none; }
  .hero-title-block h1 { font-size: 30px; }
  .hero-open-caption { display: none; }
}
@media (prefers-reduced-motion: reduce) { .hero-thumbnail { transition: none; } .is-loading { animation: none; } }
</style>
