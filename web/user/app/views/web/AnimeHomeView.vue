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
.anime-header { position: absolute; z-index: 1002; inset: 0 0 auto; height: 56px; }
.anime-header :deep(.header-bar) { height: 56px; }
.anime-header :deep(.entry-title), .anime-header :deep(.default-entry), .anime-header :deep(.download-entry) { height: 56px; color: #fff; font-size: 14px; line-height: 56px; }
.anime-header :deep(.right-entry--outside) { color: #fff; }
@media (max-width: 1139.8px) { .anime-home { --anime-wrapper-width: 1020px; } }
@media (min-width: 1140px) and (max-width: 1300.8px) { .anime-home { --anime-wrapper-width: calc(100% - 120px); } }
@media (min-width: 1301px) and (max-width: 1399.8px) { .anime-home { --anime-wrapper-width: 1180px; } }
@media (min-width: 1400px) and (max-width: 1559.8px) { .anime-home { --anime-wrapper-width: calc(100% - 120px); } }
@media (min-width: 2061px) { .anime-home { --anime-wrapper-width: 1780px; } }
</style>
