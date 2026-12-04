<script setup lang="ts">
import type { PortalVideo } from '@/api/portal'
defineProps<{ video: PortalVideo; href: string; learning?: boolean }>()
function count(n: number) { return n >= 10000 ? `${(n / 10000).toFixed(1)}万` : String(n) }
</script>

<template>
  <a class="portal-video-card" :href="href">
    <div class="video-cover">
      <img v-if="video.coverUrl" :src="video.coverUrl" :alt="video.title" loading="lazy">
      <span v-else class="missing-cover" aria-hidden="true">{{ learning ? '学' : '♫' }}</span>
      <div class="video-meta"><span>▷ {{ count(video.views) }}</span><span>{{ video.duration }}</span></div>
    </div>
    <h3 :title="video.title">{{ video.title }}</h3>
    <p>{{ video.author }}</p>
    <span v-if="learning" class="free-label">免费学习视频</span>
  </a>
</template>

<style scoped>
.portal-video-card { display: block; min-width: 0; color: #18191c; text-decoration: none; }
.video-cover { position: relative; aspect-ratio: 16 / 9; overflow: hidden; border-radius: 6px; background: #f1f2f3; }
.video-cover img { width: 100%; height: 100%; object-fit: cover; transition: transform .2s; }
a:hover img { transform: scale(1.03); }
a:hover h3 { color: #00aeec; }
.missing-cover { display: grid; height: 100%; place-items: center; color: #c9cdd2; font-size: 40px; }
.video-meta { position: absolute; bottom: 0; inset-inline: 0; display: flex; justify-content: space-between; padding: 16px 8px 6px; background: linear-gradient(transparent, #0009); color: #fff; font-size: 12px; }
h3 { margin: 9px 0 5px; font-size: 14px; line-height: 22px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
p { color: #9499a0; font-size: 12px; line-height: 20px; }
.free-label { display: block; color: #00aeb8; font-size: 14px; margin-top: 6px; }
</style>
