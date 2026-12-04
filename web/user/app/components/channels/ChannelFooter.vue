<script setup lang="ts">
const { $biliSiteHref } = useNuxtApp()
const channels = [
  ['番剧', 'www', '/anime'], ['热门', 'www', '/v/popular/all'], ['直播', 'live', '/'],
  ['漫画', 'manga', '/'], ['赛事', 'www', '/match/home'], ['游戏中心', 'game', '/platform'],
  ['会员购', 'show', '/platform/home.html'], ['下载中心', 'app', '/']
] as const
const personal = [
  ['动态', 'www', '/dynamic'], ['历史记录', 'www', '/account/history'], ['收藏', 'www', '/medialist'],
  ['消息', 'message', '/whisper'], ['个人中心', 'account', '/account/home'], ['创作中心', 'member', '/platform/home']
] as const
</script>

<template>
  <footer class="channel-footer" aria-label="网站底部导航">
    <div class="channel-footer-wrap">
      <div class="footer-link-box">
        <section class="footer-brand"><h2>mybilibili</h2><p>分享你的精彩</p><a :href="$biliSiteHref('www', '/')">返回首页</a></section>
        <section class="footer-links"><h2>传送门</h2><nav aria-label="频道入口"><a v-for="[name, family, path] in channels" :key="name" :href="$biliSiteHref(family, path)">{{ name }}</a></nav></section>
        <section class="footer-links"><h2>我的空间</h2><nav aria-label="个人入口"><a v-for="[name, family, path] in personal" :key="name" :href="$biliSiteHref(family, path)">{{ name }}</a></nav></section>
      </div>
      <p class="footer-site-note">本站内容与服务由 mybilibili 提供。</p>
    </div>
  </footer>
</template>

<style scoped>
.channel-footer { margin-top: 100px; padding: 30px 0; color: #61666d; background: #f6f7f8; font: 12px / normal 'Microsoft Yahei', Tahoma, Helvetica, Arial, '宋体', sans-serif; }
.channel-footer-wrap { box-sizing: border-box; width: 100%; padding: 0 193px; }
.footer-link-box { display: flex; gap: 40px; margin-bottom: 30px; font-size: 14px; }
.channel-footer h2 { margin: 0 0 20px; color: #9499a0; font-size: 16px; font-weight: 400; }
.channel-footer a { color: #61666d; text-decoration: none; }
.channel-footer a:hover { color: #00aeec; }
.footer-brand { flex: 1; }
.footer-brand p { margin: 0 0 10px; }
.footer-links { flex: 2; border-left: 1px solid #e3e5e7; padding-left: 40px; }
.footer-links nav { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px 20px; }
.footer-site-note { margin: 0; line-height: 24px; color: #9499a0; }
@media (max-width: 1399.9px) { .channel-footer-wrap { padding: 0 56px; } .footer-link-box { gap: 20px; } .footer-links { padding-left: 20px; } }
</style>
