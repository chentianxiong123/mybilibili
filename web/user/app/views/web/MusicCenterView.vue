<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import PortalStatus from '@/components/portal/PortalStatus.vue'
import PortalVideoCard from '@/components/portal/PortalVideoCard.vue'
import { portalApi, type PortalVideo } from '@/api/portal'
import { usePortalResource } from '@/composables/usePortalResource'
import '@/assets/site/css/portal.css'

const { $biliSiteHref } = useNuxtApp()
const latest = usePortalResource<PortalVideo>()
const ranking = usePortalResource<PortalVideo>()
const page = ref(1)
const feature = ref(0)
const hero = computed(() => latest.list.value[feature.value % Math.max(latest.list.value.length, 1)])
const query = ref('')
const keyword = ref('')
function loadLatest() { return latest.load(() => portalApi.videos('music', 'newest', page.value, 11, keyword.value)) }
function loadRanking() { return ranking.load(() => portalApi.videos('music', 'hot', 1, 20)) }
async function turn(delta: number) { page.value += delta; feature.value = 0; await loadLatest() }
async function search() { keyword.value = query.value.trim(); page.value = 1; feature.value = 0; await loadLatest() }
onMounted(() => { loadLatest(); loadRanking() })
useHead({ title: '音乐中心 · 新歌热榜 - mybilibili', htmlAttrs: { class: 'portal-document' } })
</script>

<template>
  <div class="music-page portal-page">
    <section class="music-banner"><HeaderBar :full-navigation="true" /><img v-if="hero?.coverUrl" class="music-banner-image" :src="hero.coverUrl" alt=""><div class="music-banner-shade" /><div class="music-banner-inner"><div class="music-title"><p>mybilibili 音乐</p><h1>听见热爱<br>发现新声</h1><a v-if="hero" :href="$biliSiteHref('www', `/video/${hero.id}`)">{{ hero.title }}　›</a><span v-else>每一段旋律，都值得被听见</span></div><div v-if="latest.list.value.length > 1" class="music-banners"><button v-for="(video, index) in latest.list.value.slice(0,6)" :key="video.id" :aria-label="`切换到：${video.title}`" :aria-pressed="feature === index" @click="feature = index"><img v-if="video.coverUrl" :src="video.coverUrl" alt=""><span v-else>♫</span></button></div></div></section>
    <main class="music-main">
      <nav class="music-shortcuts" aria-label="音乐导航"><a href="#new-releases"><span aria-hidden="true">♫</span>新歌速递</a><a href="#music-ranking"><span aria-hidden="true">▥</span>音乐榜</a><a :href="$biliSiteHref('www', '/c/music')"><span aria-hidden="true">◎</span>音乐分区</a><a :href="$biliSiteHref('live', '/')"><span aria-hidden="true">♬</span>看直播</a><a :href="$biliSiteHref('member', '/platform/upload/video/frame')"><span aria-hidden="true">♧</span>发布音乐</a></nav>
      <section id="new-releases" class="new-releases"><div class="music-heading"><h2><span aria-hidden="true">♫</span> 新歌速递</h2><form @submit.prevent="search"><input v-model="query" aria-label="搜索本站音乐" placeholder="搜索本站音乐" maxlength="100"><button type="submit" aria-label="搜索音乐">⌕</button></form><div v-if="latest.total.value > 11" class="music-pagination"><button :disabled="page === 1 || latest.loading.value" aria-label="上一页" @click="turn(-1)">‹</button><span>{{ page }} / {{ Math.ceil(latest.total.value / 11) }}</span><button :disabled="page * 11 >= latest.total.value || latest.loading.value" aria-label="下一页" @click="turn(1)">›</button></div></div>
        <p class="section-note">本站音乐投稿 · 按发布时间排序{{ keyword ? ` · 搜索：${keyword}` : '' }}</p>
        <PortalStatus :loading="latest.loading.value" :error="latest.error.value" :empty="!latest.list.value.length" message="暂无相关音乐投稿" @retry="loadLatest" />
        <div v-if="latest.list.value.length && !latest.loading.value && !latest.error.value" class="music-release-layout"><a class="music-feature-card" :href="$biliSiteHref('www', `/video/${latest.list.value[0].id}`)"><img v-if="latest.list.value[0].coverUrl" :src="latest.list.value[0].coverUrl" alt=""><div><h3>{{ latest.list.value[0].title }}</h3><p>{{ latest.list.value[0].author }}</p><span>立即播放 ▷</span></div></a><div class="music-release-grid"><PortalVideoCard v-for="video in latest.list.value.slice(1)" :key="video.id" :video="video" :href="$biliSiteHref('www', `/video/${video.id}`)" /></div></div>
      </section>
      <section id="music-ranking" class="music-ranking"><div class="music-heading"><h2><span aria-hidden="true">▥</span> 音乐榜</h2></div><p class="section-note">按本站音乐稿件累计播放量排序</p><PortalStatus :loading="ranking.loading.value" :error="ranking.error.value" :empty="!ranking.list.value.length" message="暂无音乐排行" @retry="loadRanking" /><div v-if="!ranking.loading.value && !ranking.error.value" class="music-rank-grid"><a v-for="(video, index) in ranking.list.value" :key="video.id" class="music-rank-row" :href="$biliSiteHref('www', `/video/${video.id}`)"><b :class="{ top: index < 3 }">{{ String(index + 1).padStart(2, '0') }}</b><img v-if="video.coverUrl" :src="video.coverUrl" alt=""><div><h3>{{ video.title }}</h3><p>{{ video.author }} · {{ video.views.toLocaleString() }} 播放</p></div><span aria-hidden="true">▷</span></a></div></section>
    </main>
  </div>
</template>

<style scoped>
.music-page { min-height: 100vh; background: #f6f7f8; color: #18191c; padding-bottom: 80px; }
.music-banner { height: 20.5078125vw; min-height: 320px; max-height: 525px; background: #14284a; position: relative; overflow: hidden; }
.music-banner :deep(.header-bar) { position: absolute; z-index: 5; }
.music-banner-image { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: .4; }
.music-banner-shade { position: absolute; inset: 0; background: linear-gradient(90deg,#102348dd,#10234855 70%,#10234899); }
.music-banner-inner { position: relative; width: calc(100% - 14.583333%); max-width: 2200px; height: 100%; margin: auto; padding-top: 64px; box-sizing: border-box; }
.music-title { padding-top: 16px; color: white; max-width: 950px; }
.music-title > p { font-size: 18px; letter-spacing: 5px; color: #b7caff; }
h1 { margin: 10px 0 12px; font-size: clamp(38px,3vw,60px); line-height: 1.1; font-weight: 600; letter-spacing: 5px; }
.music-title a { display: block; color: white; font-size: 18px; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.music-banners { position: absolute; right: 0; bottom: 12px; display: flex; gap: 8px; }
.music-banners button { width: 64px; height: 44px; border: 2px solid white; padding: 0; background: #ffffff30; cursor: pointer; color: white; }
.music-banners button[aria-pressed=true] { border-color: #fb7299; }
.music-banners img { width: 100%; height: 100%; object-fit: cover; }
.music-main { width: calc(100% - 14.583333%); max-width: 2200px; margin: auto; }
.music-shortcuts { display: grid; grid-template-columns: repeat(5,1fr); gap: 20px; padding: 56px 0; }
.music-shortcuts a { position: relative; height: 68px; display: flex; align-items: center; gap: 14px; padding: 0 22px; border-radius: 14px; background: #f8e6ef; color: #18191c; font-size: 16px; }
.music-shortcuts a:nth-child(2) { background: #d1e5fc; }
.music-shortcuts a:nth-child(3) { background: #f4e2fc; }
.music-shortcuts a:nth-child(4) { background: #c0e8e6; }
.music-shortcuts a:nth-child(5) { background: #faebd4; }
.music-shortcuts span { display: grid; place-items: center; background: #f6a7c7; color: white; width: 36px; height: 36px; border-radius: 50%; font-size: 24px; }
.music-shortcuts a:nth-child(2) span { background: #429aff; } .music-shortcuts a:nth-child(3) span { background: #dd8df5; } .music-shortcuts a:nth-child(4) span { background: #00b8ad; } .music-shortcuts a:nth-child(5) span { background: #ffbf55; }
.music-heading { display: flex; align-items: center; gap: 24px; margin-bottom: 8px; flex-wrap: wrap; }
h2 { font-size: 24px; font-weight: 600; margin: 0; } h2 span { color: #16cbb1; }
.music-heading form { margin-left: auto; display: flex; height: 32px; border: 1px solid #e3e5e7; border-radius: 6px; background: white; padding-left: 10px; }
.music-heading input { border: 0; background: transparent; width: 170px; outline: 0; font-size: 13px; }
.music-heading form button { border: 0; background: transparent; font-size: 23px; padding-inline: 10px; cursor: pointer; }
.music-pagination { display: flex; align-items: center; gap: 10px; font-size: 14px; }
.music-pagination button { border: 1px solid #e3e5e7; background: white; border-radius: 5px; width: 30px; height: 30px; font-size: 22px; cursor: pointer; }
button:disabled { opacity: .4; cursor: default; }
.section-note { font-size: 12px; color: #9499a0; margin-bottom: 16px; }
.music-release-layout { display: grid; grid-template-columns: 1.56fr 4fr; gap: 20px; }
.music-feature-card { min-height: 410px; position: relative; border-radius: 8px; overflow: hidden; background: #1b2945; color: white; display: block; }
.music-feature-card > img { width: 100%; height: 100%; object-fit: cover; position: absolute; }
.music-feature-card > div { position: absolute; bottom: 0; inset-inline: 0; background: linear-gradient(transparent,#000d); padding: 64px 20px 24px; }
.music-feature-card h3 { font-size: 22px; font-weight: 500; line-height: 1.5; }
.music-feature-card p { font-size: 14px; margin-top: 8px; color: #ddd; }
.music-feature-card span { display: inline-block; margin-top: 16px; background: #ffffff24; border: 1px solid #ffffff60; padding: 8px 20px; border-radius: 25px; font-size: 14px; }
.music-release-grid { display: grid; grid-template-columns: repeat(5,minmax(0,1fr)); gap: 20px; align-content: start; }
.music-release-grid :deep(.video-cover) { aspect-ratio: 1; }
.music-ranking { margin-top: 54px; scroll-margin-top: 24px; }
.new-releases { scroll-margin-top: 24px; }
.music-rank-grid { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 14px 40px; }
.music-rank-row { display: flex; align-items: center; gap: 16px; background: white; border-radius: 6px; padding: 12px 20px; min-width: 0; color: #18191c; }
.music-rank-row > b { width: 30px; font-size: 22px; color: #9499a0; font-weight: 500; }
.music-rank-row > b.top { color: #fb7299; }
.music-rank-row img { width: 64px; height: 64px; border-radius: 6px; object-fit: cover; }
.music-rank-row > div { min-width: 0; flex: 1; }
.music-rank-row h3 { font-size: 16px; font-weight: 500; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.music-rank-row p { color: #9499a0; font-size: 12px; margin-top: 8px; }
.music-rank-row > span { font-size: 25px; color: #61666d; }
@media(max-width: 1200px) { .music-main,.music-banner-inner { width: calc(100% - 48px); } .music-release-grid { grid-template-columns: repeat(3,minmax(0,1fr)); } .music-shortcuts { gap: 12px; } .music-shortcuts a { padding-inline: 12px; gap: 8px; font-size: 14px; } }
@media(max-width: 760px) { .music-release-layout { grid-template-columns: 1fr; } .music-feature-card { min-height: 320px; } .music-release-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } .music-shortcuts { grid-template-columns: repeat(2,1fr); padding: 24px 0; } .music-shortcuts a { height: 56px; } .music-rank-grid { grid-template-columns: 1fr; } .music-title { padding-top: 24px; } .music-title a { font-size: 14px; max-width: 95%; } .music-banners { display: none; } .music-heading form { margin-left: 0; } .music-ranking { margin-top: 30px; } }
</style>
