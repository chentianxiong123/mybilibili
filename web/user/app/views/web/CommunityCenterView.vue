<script setup lang="ts">
import { onMounted, ref } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import PortalStatus from '@/components/portal/PortalStatus.vue'
import PortalDetail from '@/components/portal/PortalDetail.vue'
import { portalApi, type PortalEntry } from '@/api/portal'
import { usePortalResource } from '@/composables/usePortalResource'
import logo from '@/assets/site/img/logo-white.png'
import '@/assets/site/css/portal.css'

const { $biliSiteHref } = useNuxtApp()
const rules = usePortalResource<PortalEntry>()
const announcements = usePortalResource<PortalEntry>()
const page = ref(1)
const selected = ref<PortalEntry | null>(null)
function loadRules() { return rules.load(() => portalApi.entries('rule', 1, 100)) }
function loadAnnouncements() { return announcements.load(() => portalApi.entries('announcement', page.value, 4)) }
async function turn(delta: number) { page.value += delta; await loadAnnouncements() }
onMounted(() => { loadRules(); loadAnnouncements() })
useHead({ title: '社区中心 - mybilibili', htmlAttrs: { class: 'portal-document' } })
</script>

<template>
  <div class="community-page portal-page">
    <div class="portal-header"><HeaderBar :is-fix-header-bar="true" :full-navigation="true" /></div>
    <section class="community-banner"><div class="banner-inner"><div class="banner-title"><img :src="logo" alt="mybilibili"><h1>社区中心</h1></div><div class="window-art" aria-hidden="true"><div class="art-toolbar"><i /><i /><i /></div><div class="art-line pink" /><div class="art-line blue" /><div class="art-bubble">···</div><div class="mini-window"><span /><span /></div></div></div></section>
    <main class="community-main">
      <h2 class="community-heading">平台规则</h2>
      <section class="rules-panel">
        <div class="rules-column"><div class="rules-art" aria-hidden="true"><div class="rules-art-title">一起守护<br><b>友善社区</b></div><div class="tv-face"><i /><i /><span>⌣</span></div></div>
          <PortalStatus :loading="rules.loading.value" :error="rules.error.value" :empty="!rules.list.value.length" message="本站社区规则尚未发布" @retry="loadRules" />
          <div v-if="!rules.loading.value && !rules.error.value" class="rule-links"><button v-for="rule in rules.list.value" :key="rule.id" @click="selected = rule"><span aria-hidden="true">▤</span>{{ rule.title }}</button></div>
        </div>
        <div class="announcements-column"><h3>社区公告</h3><PortalStatus :loading="announcements.loading.value" :error="announcements.error.value" :empty="!announcements.list.value.length" message="暂无社区公告" @retry="loadAnnouncements" /><div v-if="!announcements.loading.value && !announcements.error.value" class="announcement-list"><button v-for="(entry, index) in announcements.list.value" :key="entry.id" @click="selected = entry"><span :class="{ pink: index % 2 }">{{ entry.category || '公告' }}</span><p>{{ entry.title }}</p></button></div>
          <nav v-if="announcements.total.value > 4" class="announcement-pager" aria-label="社区公告分页"><button :disabled="page === 1 || announcements.loading.value" @click="turn(-1)">‹</button><span>{{ page }} / {{ Math.ceil(announcements.total.value / 4) }}</span><button :disabled="page * 4 >= announcements.total.value || announcements.loading.value" @click="turn(1)">更多往期公告 ›</button></nav>
        </div>
      </section>
      <h2 class="community-heading">社区服务</h2>
      <div class="service-cards"><a :href="$biliSiteHref('message', '/system')"><span aria-hidden="true">✉</span><h3>系统通知</h3><p>查看与你有关的站内通知</p></a><a :href="$biliSiteHref('member', '/platform/upload-manager/appeal')"><span aria-hidden="true">▤</span><h3>稿件申诉</h3><p>查看稿件审核和申诉进度</p></a><a :href="$biliSiteHref('account', '/account/security')"><span aria-hidden="true">◇</span><h3>账号安全</h3><p>管理账号的安全设置</p></a></div>
    </main>
    <PortalDetail :entry="selected" @close="selected = null" />
  </div>
</template>

<style scoped>
.community-page { min-height: 100vh; background: #f6f7f8; color: #18191c; padding-bottom: 80px; }
.portal-header { height: 64px; }
.community-banner { height: 200px; background: #00a1ce; overflow: hidden; }
.banner-inner { position: relative; max-width: 1280px; height: 100%; margin: auto; }
.banner-title { position: absolute; top: 46px; left: 290px; color: white; z-index: 1; }
.banner-title img { width: 100px; height: 48px; object-fit: contain; }
h1 { font-size: 40px; line-height: 1.4; font-weight: 600; letter-spacing: 2px; margin-top: 8px; }
.window-art { position: absolute; width: 370px; height: 220px; border: 3px solid #246c9b; border-radius: 28px; background: #fff; left: 650px; top: 10px; transform: rotate(-5deg); }
.art-toolbar { height: 35px; border-bottom: 3px solid #246c9b; background: #95dcff; border-radius: 24px 24px 0 0; display: flex; gap: 6px; padding-left: 18px; align-items: center; }
.art-toolbar i { width: 10px; height: 10px; border: 2px solid #246c9b; border-radius: 4px; background: #ff77a7; }
.art-toolbar i:nth-child(2) { background: #fff; }
.art-line { height: 18px; border: 2px solid #246c9b; border-radius: 4px; margin: 18px 20px 0; width: 175px; }
.art-line.pink { background: #ff77a7; border-color: #d63b7b; } .art-line.blue { background: #95dcff; width: 105px; height: 12px; margin-top: 8px; }
.art-bubble { position: absolute; right: -20px; top: -28px; width: 64px; height: 50px; border-radius: 10px; border: 3px solid #246c9b; color: #246c9b; background: white; font-size: 36px; text-align: center; }
.mini-window { position: absolute; right: -60px; bottom: -40px; width: 220px; height: 110px; background: #95dcff; border: 3px solid #246c9b; border-radius: 16px; transform: rotate(14deg); padding: 18px; box-sizing: border-box; }
.mini-window span { display: block; background: white; border: 2px solid #246c9b; height: 10px; border-radius: 4px; margin-bottom: 10px; width: 130px; }
.mini-window span+span { width: 80px; }
.community-main { max-width: 1280px; margin: auto; }
.community-heading { display: flex; justify-content: center; align-items: center; gap: 24px; margin: 50px 0 46px; font-size: 34px; font-weight: 600; }
.community-heading::before,.community-heading::after { content: ''; width: 18px; height: 8px; border-radius: 4px; background: #00aeec; box-shadow: 13px 0 #fb7299; transform: rotate(-60deg); margin: 0 10px; }
.rules-panel { margin-inline: 20px; background: white; border-radius: 16px; padding: 48px 20px; display: grid; grid-template-columns: 1.1fr 1fr; gap: 48px; min-height: 508px; box-sizing: border-box; }
.rules-art { height: 224px; background: repeating-linear-gradient(0deg,transparent,transparent 24px,#ffffff06 25px),repeating-linear-gradient(90deg,#15143a,#15143a 24px,#ffffff15 25px); position: relative; overflow: hidden; padding: 26px 36px; box-sizing: border-box; }
.rules-art-title { color: #fff; font-size: 32px; line-height: 1.6; position: relative; z-index: 1; }
.rules-art-title b { font-size: 38px; }
.tv-face { width: 180px; height: 150px; background: #96b7d0; border: 6px solid #080d22; border-radius: 30px; position: absolute; right: 34px; top: 40px; transform: rotate(-8deg); display: flex; gap: 60px; padding: 32px 30px; box-sizing: border-box; }
.tv-face i { width: 12px; height: 35px; background: #080d22; border-radius: 4px; }
.tv-face span { position: absolute; left: 65px; bottom: 8px; font-size: 48px; color: #080d22; }
.rule-links { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 24px 20px; margin-top: 26px; padding-inline: 26px; }
.rule-links button { display: flex; align-items: center; gap: 14px; border: 0; text-align: left; background: transparent; color: #61666d; font-size: 24px; cursor: pointer; }
.rule-links span { color: #00aeec; font-size: 36px; }
.rules-column :deep(.portal-status) { min-height: 125px; }
.announcements-column { padding-right: 6px; }
.announcements-column h3 { font-size: 24px; font-weight: 500; margin: 0 0 24px; }
.announcement-list { display: grid; gap: 20px; }
.announcement-list button { display: flex; gap: 18px; align-items: center; text-align: left; background: transparent; border: 0; padding: 0; cursor: pointer; color: #18191c; min-height: 52px; }
.announcement-list span { flex-shrink: 0; color: #00aeec; background: #e0f6ff; font-size: 22px; padding: 4px 8px; border-radius: 3px; max-width: 95px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.announcement-list .pink { color: #fb7299; background: #fff0f5; }
.announcement-list p { font-size: 23px; line-height: 1.5; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.announcement-list button:hover p,.rule-links button:hover { color: #00aeec; }
.announcement-pager { display: flex; justify-content: flex-end; align-items: center; gap: 14px; border-top: 1px solid #f1f2f3; margin-top: 24px; padding-top: 24px; color: #9499a0; }
.announcement-pager button { background: transparent; border: 0; cursor: pointer; color: #9499a0; font-size: 18px; }
button:disabled { opacity: .45; cursor: default; }
.service-cards { display: grid; grid-template-columns: repeat(3,1fr); gap: 24px; margin: 0 20px; }
.service-cards a { background: white; border-radius: 12px; padding: 30px; text-align: center; color: #18191c; }
.service-cards span { font-size: 40px; color: #00aeec; }
.service-cards h3 { font-size: 22px; font-weight: 500; margin: 12px 0; }
.service-cards p { font-size: 14px; color: #9499a0; }
@media(max-width: 1100px) { .banner-title { left: 15%; } .window-art { left: 52%; } .rules-panel { gap: 24px; } .tv-face { right: -20px; opacity: .65; } }
@media(max-width: 760px) { .rules-panel { grid-template-columns: 1fr; padding: 24px 16px; } .community-heading { font-size: 28px; margin: 32px 0; } .banner-title { left: 24px; } .window-art { opacity: .4; } .service-cards { grid-template-columns: 1fr; } .rule-links { padding: 0; } .rule-links button { font-size: 18px; } .announcements-column h3 { margin-top: 12px; } .announcement-list p { font-size: 18px; } }
</style>
