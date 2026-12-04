<script setup lang="ts">
import { animeIndexYears } from '@/composables/useAnimeChannel'

const years = animeIndexYears()
const orders = [
  { label: '追番人数', value: 'follow' },
  { label: '更新时间', value: 'update' },
  { label: '最高评分', value: 'score' },
  { label: '播放数量', value: 'play' },
]
const styles = ['原创', '漫画改', '小说改', '游戏改', '特摄', '布袋戏', '热血', '穿越', '奇幻', '战斗']
const orderGroups = [orders.slice(0, 2), orders.slice(2, 4)]
const styleGroups = Array.from({ length: 5 }, (_, index) => styles.slice(index * 2, index * 2 + 2))
const yearGroups = Array.from({ length: 4 }, (_, index) => [years[index], years[index + 4]])
</script>

<template>
  <nav class="anime-index anime-wrapper" aria-label="番剧分类索引">
    <div class="index-card index-orders">
      <a class="index-heading" href="/anime/index">番剧索引<span aria-hidden="true">›</span></a>
      <div class="index-links">
        <div v-for="(group, index) in orderGroups" :key="index" class="index-link-group">
          <a v-for="order in group" :key="order.value" :href="`/anime/index?order=${order.value}`">{{ order.label }}</a>
        </div>
      </div>
      <svg class="index-watermark" viewBox="0 0 100 100" aria-hidden="true"><path d="M57 9C34 35 29 44 29 59a25 25 0 0 0 50 0c0-12-7-22-13-29 0 13-7 15-10 8-4-9 1-29 1-29Z" /></svg>
    </div>
    <div class="index-card index-styles">
      <a class="index-heading" href="/anime/index">类型风格<span aria-hidden="true">›</span></a>
      <div class="index-links style-links">
        <div v-for="(group, index) in styleGroups" :key="index" class="index-link-group">
          <a v-for="style in group" :key="style" :href="`/anime/index?style=${encodeURIComponent(style)}`">{{ style }}</a>
        </div>
      </div>
      <svg class="index-watermark" viewBox="0 0 100 100" aria-hidden="true"><path d="m45 10 17 17-17 17-17-17Zm27 30 17 17-17 17-17-17ZM23 40l17 17-17 17L6 57Zm22 30 17 17-17 17-17-17Z" /></svg>
    </div>
    <div class="index-card index-years">
      <a class="index-heading" href="/anime/index">首播时间<span aria-hidden="true">›</span></a>
      <div class="index-links year-links">
        <div v-for="(group, index) in yearGroups" :key="index" class="index-link-group">
          <a v-for="year in group" :key="year" :href="`/anime/index?year=${year}`">{{ year }}</a>
        </div>
      </div>
      <svg class="index-watermark" viewBox="0 0 100 100" aria-hidden="true"><circle cx="51" cy="51" r="39" /><path d="M51 26v26l17 15" /></svg>
    </div>
  </nav>
</template>

<style scoped>
.anime-index { display: flex; gap: 20px; margin-top: 76px; height: 118px; }
.index-card { position: relative; flex: 0 0 calc(25% - 15px); min-width: 0; padding: 16px 20px; border-radius: 8px; overflow: hidden; }
.index-orders { background: linear-gradient(83.84deg, rgba(255,139,244,.12), rgba(255,139,244,.07)); }
.index-styles { background: linear-gradient(83.84deg, rgba(108,226,169,.12), rgba(108,226,169,.07)); }
.index-years { background: linear-gradient(83.84deg, rgba(114,184,255,.12), rgba(114,184,255,.07)); }
.index-heading { position: relative; z-index: 1; display: inline-flex; gap: 8px; align-items: center; color: #18191c; font-size: 20px; line-height: 28px; font-weight: 600; text-decoration: none; }
.index-heading span { font-size: 27px; line-height: 20px; font-weight: 400; }
.index-links { position: relative; z-index: 1; margin-top: 8px; display: flex; flex-wrap: wrap; align-content: flex-start; height: 50px; overflow: hidden; }
.index-link-group { display: flex; flex: 0 0 auto; flex-direction: column; gap: 10px; margin-right: 32px; }
.index-link-group:last-child { margin-right: 0; }
.index-links a { color: #61666d; font-size: 15px; line-height: 21px; font-weight: 400; text-decoration: none; white-space: nowrap; }
.index-watermark { position: absolute; width: 110px; height: 110px; bottom: -3px; right: 3px; fill: none; stroke: currentColor; stroke-width: 8; stroke-linecap: round; stroke-linejoin: round; opacity: .055; pointer-events: none; }
.index-orders .index-watermark { color: #ef5bde; }
.index-styles .index-watermark { color: #3cc78d; }
.index-years .index-watermark { color: #5dacf1; }
a:hover { color: #00aeec; }
a:focus-visible { outline: 2px solid #00aeec; outline-offset: 3px; border-radius: 2px; }
@media (max-width: 1300.8px) { .index-card { flex-basis: calc(33.333333% - 13.333333px); } }
</style>
