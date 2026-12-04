<script setup lang="ts">
import { onMounted, ref } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import { getBackgroundImage } from '@/api/banner'
import logo from '@/assets/site/img/logo-white.png'

const background = ref('')
onMounted(async () => {
  try {
    const response = await getBackgroundImage()
    background.value = (Array.isArray(response?.data) ? response.data : []).find(item => item.imageUrl)?.imageUrl || ''
  } catch { /* Keep the site's own default artwork when no banner is configured. */ }
})

const { $biliSiteHref } = useNuxtApp()
const channels = [
  ['番剧', 'www', '/anime'], ['电影', 'www', '/movie'], ['国创', 'www', '/guochuang'],
  ['电视剧', 'www', '/tv'], ['综艺', 'www', '/variety'], ['纪录片', 'www', '/documentary'],
  ['动画', 'www', '/c/douga'], ['游戏', 'www', '/c/game'], ['鬼畜', 'www', '/c/kichiku'],
  ['音乐', 'www', '/c/music'], ['舞蹈', 'www', '/c/dance'], ['影视', 'www', '/c/cinephile'],
  ['娱乐', 'www', '/c/ent'], ['知识', 'www', '/c/knowledge'], ['科技数码', 'www', '/c/tech'],
  ['资讯', 'www', '/c/information'], ['美食', 'www', '/c/food'], ['小剧场', 'www', '/c/shortplay'],
  ['汽车', 'www', '/c/car'], ['时尚美妆', 'www', '/c/fashion'], ['体育运动', 'www', '/c/sports'],
  ['动物', 'www', '/c/animal'], ['vlog', 'www', '/c/vlog'], ['绘画', 'www', '/c/painting'],
  ['人工智能', 'www', '/c/ai'], ['家装房产', 'www', '/c/home'], ['户外', 'www', '/c/outdoors'],
] as const
// These are existing destinations; the channel labels retain the site's own scope.
const extras = [
  ['专栏', 'www', '/read/home', 'icon-zhuanlan'], ['直播', 'live', '/', 'icon-zhibo'],
  ['动态', 'www', '/dynamic', 'icon-fengche'], ['知识', 'www', '/v/36', 'icon-dianshi'],
  ['社区', 'www', '/dynamic', 'icon-pinglun'], ['音乐', 'www', '/v/3', 'icon-yinle'],
] as const
</script>

<template>
  <header class="channel-masthead">
    <div class="masthead-banner" :style="background ? { backgroundImage: `url(${JSON.stringify(background)})` } : undefined">
      <HeaderBar :full-navigation="true" />
      <a class="masthead-logo" :href="$biliSiteHref('www', '/')" aria-label="返回首页"><img :src="logo" alt="mybilibili"></a>
    </div>
    <nav class="masthead-channels" aria-label="频道导航">
      <div class="channel-shortcuts">
        <a :href="$biliSiteHref('www', '/dynamic')"><span class="shortcut-disc dynamic-disc"><i class="iconfont icon-fengche" /></span><span>动态</span></a>
        <a :href="$biliSiteHref('www', '/v/popular/all')"><span class="shortcut-disc popular-disc"><i class="iconfont icon-huo" /></span><span>热门</span></a>
      </div>
      <div class="masthead-channel-grid">
        <a v-for="([name, family, path], index) in channels" :key="name" :href="$biliSiteHref(family, path)" class="channel-chip" :class="`channel-position-${index + 1}`">{{ name }}</a>
        <details class="channel-more"><summary>更多<span aria-hidden="true">⌄</span></summary><div class="more-channel-list"><a v-for="[name, family, path] in channels" :key="name" :href="$biliSiteHref(family, path)">{{ name }}</a></div></details>
      </div>
      <div class="masthead-extra-grid">
        <a v-for="[name, family, path, icon] in extras" :key="name" :href="$biliSiteHref(family, path)"><i :class="['iconfont', icon]" aria-hidden="true" />{{ name }}</a>
      </div>
    </nav>
  </header>
</template>

<style scoped>
.channel-masthead { width: 100%; font-size: 14px; line-height: 1.6; color: #18191c; background: #fff; }
.channel-masthead a { color: inherit; text-decoration: none; }
.masthead-banner { position: relative; height: 9.375vw; min-height: 155px; max-height: 240px; background: linear-gradient(135deg, #667eea, #764ba2); background-position: center; background-size: cover; }
.masthead-banner::before { content: ''; position: absolute; inset: 0 0 auto; height: 100px; background: linear-gradient(rgba(0,0,0,.4), transparent); pointer-events: none; }
.masthead-logo { position: absolute; bottom: 10px; left: max(56px, calc((100% - 2078px) / 2)); height: 78px; }
.masthead-logo img { display: block; height: 100%; width: auto; object-fit: contain; }
.masthead-channels { box-sizing: border-box; position: relative; display: flex; align-items: center; height: 130px; max-width: 2078px; margin: 0 auto; }
.channel-shortcuts { display: flex; flex: 0 0 156px; }
.channel-shortcuts > a { display: flex; flex-direction: column; align-items: center; width: 46px; margin-right: 32px; }
.shortcut-disc { display: flex; align-items: center; justify-content: center; width: 46px; height: 46px; border-radius: 50%; margin-bottom: 6px; color: #fff; }
.shortcut-disc i { font-size: 28px; }
.dynamic-disc { background: #ff9212; }
.popular-disc { background: #f07775; }
.masthead-channel-grid { position: relative; flex: 1; min-width: 0; display: grid; grid-template-columns: repeat(14, minmax(0, 1fr)); grid-template-rows: repeat(2, 32px); grid-auto-flow: column; gap: 10px; margin-right: 30px; }
.channel-chip, .channel-more > summary { display: flex; align-items: center; justify-content: center; box-sizing: border-box; height: 32px; padding: 0 2px; color: #61666d !important; background: #f6f7f8; border: 1px solid #f1f2f3; border-radius: 6px; white-space: nowrap; }
.channel-chip:hover, .channel-more > summary:hover { background: #e3e5e7; }
.channel-more > summary { cursor: pointer; list-style: none; }
.channel-more > summary::-webkit-details-marker { display: none; }
.channel-more > summary span { margin-left: 5px; }
.more-channel-list { position: absolute; z-index: 1010; top: 100%; right: 0; display: grid; grid-template-columns: repeat(4, minmax(60px, 1fr)); padding: 16px; margin-top: 8px; gap: 12px; border: 1px solid #e3e5e7; border-radius: 8px; background: #fff; box-shadow: 0 4px 16px #00000014; }
.more-channel-list a:hover, .masthead-extra-grid a:hover { color: #00aeec; }
.masthead-extra-grid { display: grid; grid-template-columns: 1fr 1fr 1.32fr; grid-template-rows: repeat(2, 32px); gap: 10px 4px; flex: 0 0 258px; box-sizing: border-box; border-left: 1px solid #e3e5e7; padding-left: 22px; }
.masthead-extra-grid a { display: flex; align-items: center; gap: 4px; white-space: nowrap; color: #61666d; }
.masthead-extra-grid i { font-size: 20px; }
.masthead-banner :deep(.download-entry) { margin-left: 0; margin-right: 0; }
.masthead-banner :deep(.right-entry--outside), .masthead-banner :deep(.upload-entry) { color: #fff; }
@media (max-width: 2199.9px) {
  .masthead-channels { max-width: 2270px; padding: 0 96px; height: 120px; }
  .channel-shortcuts { flex-basis: 140px; }
  .channel-shortcuts > a { margin-right: 24px; }
  .masthead-channel-grid { grid-template-columns: repeat(12, minmax(0, 1fr)); }
  .channel-chip:nth-child(n+24) { display: none; }
}
@media (max-width: 1700.9px) {
  .masthead-channels { padding: 0 64px; height: 110px; }
  .masthead-channel-grid { grid-template-columns: repeat(11, minmax(0, 1fr)); grid-template-rows: repeat(2, 28px); }
  .channel-chip:nth-child(n+22) { display: none; }
  .channel-shortcuts { flex-basis: 140px; }
  .shortcut-disc, .channel-shortcuts > a { width: 40px; }
  .shortcut-disc { height: 40px; }
  .channel-shortcuts > a { margin-right: 30px; }
  .channel-chip, .channel-more > summary { height: 28px; }
  .masthead-extra-grid { flex-basis: 240px; grid-template-rows: repeat(2, 28px); }
}
@media (max-width: 1366.9px) {
  .masthead-channels { padding: 0 56px; height: 100px; }
  .masthead-channel-grid { grid-template-columns: repeat(9, minmax(0, 1fr)); margin-right: 20px; }
  .channel-chip:nth-child(n+18) { display: none; }
  .channel-shortcuts { flex-basis: 112px; }
  .channel-shortcuts > a { margin-right: 16px; }
  .masthead-extra-grid { flex-basis: 230px; }
  .masthead-banner :deep(.download-entry) { display: none; }
}
</style>
