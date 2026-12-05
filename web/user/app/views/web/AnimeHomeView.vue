<script setup lang="ts">
import { onMounted } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import AnimeHero from '@/components/channels/AnimeHero.vue'
import ChannelFooter from '@/components/channels/ChannelFooter.vue'
import AnimeIndexLinks from '@/components/channels/AnimeIndexLinks.vue'
import AnimePosterSection from '@/components/channels/AnimePosterSection.vue'
import AnimeFeature from '@/components/channels/AnimeFeature.vue'
import { useAnimeChannel } from '@/composables/useAnimeChannel'

const {
  videos, banners, loading, bannersLoading, error, bannerError,
  selectedBannerIndex, rankedVideos, featuredVideos, selectedFeatureIndex,
  selectBanner, selectFeature, load,
} = useAnimeChannel()

const channelLinks = [
  { name: '国创', href: '/guochuang', icon: 'M4 17c0-6 5-10 11-10l3-4 2 4 2 3v7h-4l-2 3H9l-2-3H4Zm5-7h.01M15 5l-2-3' },
  { name: 'UP动画', href: '/c/douga', icon: 'M4 5h16v14H4zM8 2l4 3 4-3M10 9l6 3-6 3z' },
  { name: '电影', href: '/movie/', icon: 'M3 8v8a3 3 0 0 0 3 3h3a3 3 0 0 0 3-3v-3h0v3a3 3 0 0 0 3 3h3a3 3 0 0 0 3-3V8M3 12h18M12 12h0M4 8V5m16 3V5' },
  { name: '电视剧', href: '/tv', icon: 'M5 7h14v13H5zM8 2l4 5 4-5M9 11h6m-6 4h6' },
  { name: '纪录片', href: '/documentary', icon: 'M3 12c4-7 14-7 18 0-4 7-14 7-18 0ZM12 8v8M8 9l1 6m7-6-1 6' },
  { name: '综艺', href: '/variety', icon: 'm4 14 5-9 11 5-5 9-11-5Zm5-9 2 10m-3 6 2-4' },
]

onMounted(() => { void load() })
</script>

<template>
  <div class="anime-home">
    <div class="anime-header"><HeaderBar :full-navigation="true" /></div>
    <AnimeHero
      :banners="banners"
      :selected-index="selectedBannerIndex"
      :loading="bannersLoading"
      :error="bannerError"
      @select="selectBanner"
      @retry="load"
    />
    <main class="anime-main">
      <AnimeIndexLinks />
      <div class="anime-wrapper anime-content">
        <AnimePosterSection title="番剧热播榜" :videos="rankedVideos" :loading="loading" :error="error" ranked more-href="/anime/index?order=play" @retry="load" />
        <AnimeFeature :videos="featuredVideos" :selected-index="selectedFeatureIndex" :loading="loading" :error="error" @select="selectFeature" @retry="load" />
        <AnimePosterSection title="猜你喜欢" :videos="videos" :loading="loading" :error="error" @retry="load" />
      </div>
    </main>
    <div class="anime-rail-container">
      <nav class="anime-channel-rail" aria-label="更多视频频道">
        <a v-for="channel in channelLinks" :key="channel.href" :href="channel.href">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="channel.icon" /></svg>
          <span>{{ channel.name }}</span>
        </a>
      </nav>
    </div>
    <ChannelFooter />
  </div>
</template>

<style scoped>
.anime-home {
  --anime-wrapper-width: calc(100% - 280px);
  position: relative;
  max-width: 2560px;
  min-width: 1100px;
  min-height: 100vh;
  margin-inline: auto;
  padding-bottom: 80px;
  overflow: clip;
  background: #fff;
  color: #18191c;
  font-size: 16px;
  font-style: normal;
  font-weight: 400;
  line-height: normal;
}
.anime-home :deep(*) { box-sizing: border-box; }
.anime-home :deep(.anime-wrapper) { width: var(--anime-wrapper-width); max-width: 1780px; margin-inline: auto; }
.anime-home :deep(.hero-thumbnails.anime-wrapper) { width: calc(var(--anime-wrapper-width) + 6px); max-width: 1786px; }
.anime-main { display: flow-root; }
.anime-rail-container { position: fixed; inset: 0; z-index: 20; width: var(--anime-wrapper-width); max-width: 1780px; margin-inline: auto; pointer-events: none; }
/* The reference anchors its channel group above the lower utility area:
   40px bottom inset + 113px for utility controls and their spacing. */
.anime-channel-rail { position: absolute; bottom: 153px; left: calc(100% + 20px); box-sizing: content-box; width: 42px; border: 1px solid #e3e5e7; border-radius: 6px; background: #fff; pointer-events: auto; font-size: 11px; line-height: normal; text-align: center; }
.anime-channel-rail a { display: block; padding-block: 6px; line-height: normal; color: #18191c; text-decoration: none; }
.anime-channel-rail a:first-child { padding-top: 8px; }
.anime-channel-rail span { display: block; line-height: normal; }
.anime-channel-rail a:hover, .anime-channel-rail a:focus-visible { color: #00aeec; background: #f6f7f8; }
.anime-channel-rail svg { display: inline; width: 24px; height: 24px; vertical-align: baseline; }
@media (max-width: 1139.8px) {
  .anime-rail-container { width: 100vw; max-width: none; margin-inline: 0; }
  .anime-channel-rail { left: calc(100% - 70px); }
}
.anime-header { position: absolute; z-index: 1002; inset: 0 0 auto; height: 64px; }
.anime-header :deep(.entry-title), .anime-header :deep(.default-entry), .anime-header :deep(.download-entry) { color: #fff; }
.anime-header :deep(.right-entry--outside) { color: #fff; }
@media (max-width: 1139.8px) { .anime-home { --anime-wrapper-width: 1020px; } }
@media (min-width: 1140px) and (max-width: 1300.8px) { .anime-home { --anime-wrapper-width: calc(100% - 120px); } }
@media (min-width: 1301px) and (max-width: 1399.8px) { .anime-home { --anime-wrapper-width: 1180px; } }
@media (min-width: 1400px) and (max-width: 1559.8px) { .anime-home { --anime-wrapper-width: calc(100% - 120px); } }
@media (min-width: 2061px) { .anime-home { --anime-wrapper-width: 1780px; } }
</style>
