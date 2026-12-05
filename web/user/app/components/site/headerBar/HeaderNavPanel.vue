<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { portalApi, type PortalEntry } from '@/api/portal'
import { usePortalResource } from '@/composables/usePortalResource'
import { downloadAvailability } from '@/utils/downloadCenter'
import HeaderPanelIcon from './HeaderPanelIcon.vue'

const props = defineProps<{ kind: 'game' | 'manga' | 'match' | 'activity' | 'download' | 'vip' | 'login' | 'upload'; loggedIn?: boolean }>()
const emit = defineEmits<{ login: [] }>()
const { $biliSiteHref } = useNuxtApp()
const activityHref = $biliSiteHref('www', '/blackboard/era/reward-activity-list-page.html#/list')
const { list, loading, error, load } = usePortalResource<PortalEntry>()
function refresh() { return load(() => portalApi.entries('activity', 1, 3)) }
onMounted(() => { if (props.kind === 'activity') void refresh() })
const content = computed(() => ({
  game: { title: '游戏中心', secondary: '新游预告', empty: '暂无已发布游戏', otherEmpty: '暂无新游预告', href: $biliSiteHref('game', '/platform') },
  manga: { title: '漫画推荐', secondary: '人气漫画', empty: '暂无已发布漫画', otherEmpty: '暂无漫画排行', href: $biliSiteHref('manga', '/') },
  match: { title: '热门赛事', secondary: '精彩预告', empty: '暂无已发布赛事', otherEmpty: '暂无赛事预告', href: $biliSiteHref('www', '/match/home/') },
}))
const loginBenefits = ['免费看高清视频', '多端同步播放记录', '发表弹幕/评论', '热门番剧影视看不停']
const vipBenefits = ['热剧抢先看', '会员免费看', '4K超清画质', '会员专属装扮']
const uploads = [
  { title: '专栏投稿', path: '/platform/upload/text/new-article', icon: 'article' },
  { title: '视频投稿', path: '/platform/upload/video/frame', icon: 'video' },
  { title: '投稿管理', path: '/platform/upload-manager/manuscript', icon: 'manage' },
] as const
</script>

<template>
  <section v-if="kind === 'game' || kind === 'manga' || kind === 'match'" class="header-nav-panel catalog-panel" :class="kind + '-panel'" :aria-label="content[kind].title">
    <div class="catalog-featured"><h3>{{ content[kind].title }}</h3><div class="catalog-empty" role="status"><span aria-hidden="true">⌑</span>{{ content[kind].empty }}</div><a class="panel-more" :href="content[kind].href" target="_blank" rel="noopener">进入{{ content[kind].title }} ›</a></div>
    <div class="catalog-ranking"><h3>{{ content[kind].secondary }}</h3><div class="catalog-empty" role="status">{{ content[kind].otherEmpty }}</div></div>
  </section>
  <section v-else-if="kind === 'activity'" class="header-nav-panel activity-panel" aria-label="活动推荐">
    <h3>热门活动<a :href="activityHref" target="_blank" rel="noopener">全部活动 ›</a></h3>
    <div v-if="loading || error || !list.length" class="catalog-empty" :role="error ? 'alert' : 'status'">{{ loading ? '加载中…' : error || '暂无已发布活动，敬请期待' }}<button v-if="error" @click="refresh">重新加载</button></div>
    <a v-for="entry in list" :key="entry.id" class="activity-item" :href="activityHref" target="_blank" rel="noopener"><img v-if="entry.coverUrl" :src="entry.coverUrl" alt=""><div><strong>{{ entry.title }}</strong><p>{{ entry.summary }}</p></div></a>
  </section>
  <section v-else-if="kind === 'download'" class="header-nav-panel download-panel" aria-label="客户端下载">
    <div class="download-options"><div><h3>手机版</h3><div class="device-icon" aria-hidden="true">▯</div><p>{{ downloadAvailability.statusText }}</p></div><div><h3>Windows端</h3><div class="device-icon" aria-hidden="true">▦</div><p>适合 WIN 系统设备</p><button disabled>{{ downloadAvailability.statusText }}</button></div></div>
    <a class="download-more" :href="$biliSiteHref('app', '/')" target="_blank" rel="noopener">点击查看更多下载内容 ›</a>
  </section>
  <section v-else-if="kind === 'vip'" class="header-nav-panel vip-panel" aria-label="大会员特权">
    <div class="vip-banner"><strong>大会员</strong><p>与你一起，发现更多精彩</p></div>
    <div class="vip-details"><div><h3>大会员特权</h3><div class="vip-benefits"><div v-for="(benefit, index) in vipBenefits" :key="benefit"><span class="vip-benefit-icon" aria-hidden="true">{{ ['▷', 'FREE', '4K', '✧'][index] }}</span><span>{{ benefit }}</span></div></div></div><div class="vip-availability">权益服务<br>暂未开放</div></div>
    <div class="vip-offer"><span>探索大会员权益</span><a :href="$biliSiteHref('account', '/big')" target="_blank" rel="noopener">查看会员中心</a></div>
  </section>
  <section v-else-if="kind === 'login'" class="header-nav-panel login-panel" aria-label="登录后你可以">
    <p>登录后你可以:</p><div class="login-benefits"><div v-for="(benefit, index) in loginBenefits" :key="benefit"><HeaderPanelIcon :name="(['hd', 'clock', 'comment', 'play'] as const)[index]!" />{{ benefit }}</div></div><button class="login-now" @click="emit('login')">立即登录</button><p class="register-prompt">首次使用？ <button @click="emit('login')">点我注册</button></p>
  </section>
  <nav v-else-if="kind === 'upload'" class="header-nav-panel upload-panel" aria-label="投稿入口">
    <div class="upload-options"><a v-for="item in uploads" :key="item.path" :href="$biliSiteHref('member', item.path)" target="_blank" rel="noopener" @click="!loggedIn && ($event.preventDefault(), emit('login'))"><HeaderPanelIcon :name="item.icon" />{{ item.title }}</a></div>
    <a class="upload-feature" :href="$biliSiteHref('member', '/platform/upload/video/frame')" target="_blank" rel="noopener" @click="!loggedIn && ($event.preventDefault(), emit('login'))"><strong>开始创作</strong><span>上传视频，分享你的精彩</span></a>
    <a class="upload-feature creator-feature" :href="$biliSiteHref('member', '/platform/home')" target="_blank" rel="noopener" @click="!loggedIn && ($event.preventDefault(), emit('login'))"><strong>创作中心</strong><span>查看作品与创作数据</span></a>
  </nav>
</template>

<style scoped>
.header-nav-panel { box-sizing: border-box; color: #18191c; font: 14px / 1.5 -apple-system, BlinkMacSystemFont, 'Helvetica Neue', Helvetica, Arial, 'PingFang SC', 'Microsoft YaHei', sans-serif; text-align: left; max-width: calc(100vw - 2px); }
.header-nav-panel * { box-sizing: border-box; }
h3,p { margin: 0; } h3 { font-size: 14px; font-weight: 500; }
a { color: inherit; text-decoration: none; } a:hover { color: #00aeec; }
button { font: inherit; cursor: pointer; } button:disabled { cursor: default; }
button:focus-visible,a:focus-visible { outline: 2px solid #00aeec; outline-offset: 2px; }
.catalog-panel { display: flex; width: 450px; min-height: 295px; padding: 20px; gap: 20px; }
.manga-panel { width: 506px; min-height: 266px; } .match-panel { width: 650px; min-height: 300px; }
.catalog-featured { flex: 1; min-width: 0; } .catalog-ranking { width: 40%; border-left: 1px solid #f1f2f3; padding-left: 20px; }
.catalog-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; min-height: 170px; font-size: 13px; color: #9499a0; }
.catalog-empty > span { font-size: 40px; color: #c9cdd2; } .catalog-empty button { background: #fff; border: 1px solid #00aeec; border-radius: 4px; color: #00aeec; }
.panel-more { display: block; text-align: center; font-size: 12px; color: #61666d; }
.activity-panel { width: 360px; padding: 20px; } .activity-panel h3 { display: flex; justify-content: space-between; } .activity-panel h3 a { color: #9499a0; font-size: 12px; }
.activity-item { display: flex; gap: 12px; margin-top: 16px; } .activity-item img { width: 64px; height: 64px; object-fit: cover; border-radius: 4px; } .activity-item div { min-width: 0; } .activity-item strong { font-weight: 500; } .activity-item p { color: #9499a0; font-size: 12px; overflow: hidden; text-overflow: ellipsis; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
.download-panel { width: 387px; min-height: 210px; padding-top: 20px; }
.download-options { display: flex; text-align: center; } .download-options > div { flex: 1; } .download-options > div+div { border-left: 1px solid #e3e5e7; } .download-options p { font-size: 12px; color: #9499a0; } .device-icon { font-size: 48px; line-height: 62px; color: #00aeec; }
.download-options button { background: #f6f7f8; border: 0; border-radius: 4px; color: #9499a0; margin-top: 8px; padding: 4px 12px; font-size: 12px; } .download-more { display: block; margin-top: 12px; border-top: 1px solid #f1f2f3; text-align: center; height: 36px; line-height: 36px; color: #9499a0; font-size: 12px; }
.vip-panel { width: 442px; min-height: 425px; padding: 12px; }
.vip-banner { display: flex; flex-direction: column; justify-content: center; align-items: center; height: 186px; background: linear-gradient(120deg,#fff0f5,#ffe5ee 55%,#fff5e9); color: #fb7299; }
.vip-banner strong { font-size: 42px; font-weight: 700; } .vip-banner p { font-size: 16px; }
.vip-details { display: flex; gap: 16px; padding: 12px; height: 142px; } .vip-details>div:first-child { flex: 1; }
.vip-panel h3 { font-size: 16px; font-weight: 600; }
.vip-benefits { display: grid; grid-template-columns: repeat(2,1fr); gap: 16px 8px; padding-top: 12px; }
.vip-benefits>div { display: flex; align-items: center; gap: 5px; white-space: nowrap; }
.vip-benefit-icon { display: grid; place-items: center; width: 26px; height: 26px; flex-shrink: 0; font-size: 12px; color: #fb7299; border: 1px solid #fb7299; border-radius: 4px; }
.vip-availability { display: grid; place-content: center; align-self: center; width: 94px; height: 94px; background: #f6f7f8; color: #9499a0; font-size: 12px; text-align: center; }
.vip-offer { display: flex; align-items: center; justify-content: space-between; height: 72px; padding: 12px; background: #fff0f5; color: #fb7299; }
.vip-offer a { border-radius: 6px; width: 140px; text-align: center; line-height: 44px; color: #fff; background: #fb7299; }
.login-panel { min-height: 235px; width: 359px; padding: 20px; } .login-benefits { display: grid; grid-template-columns: repeat(2,1fr); gap: 16px 16px; margin: 20px 0; font-size: 14px; white-space: nowrap; } .login-benefits>div { display: flex; align-items: center; gap: 8px; } .login-benefits .panel-icon { color: #00aeec; font-size: 19px; width: 22px; line-height: 20px; }
.login-now { width: 100%; height: 40px; border: 0; border-radius: 8px; background: #00aeec; color: #fff; } .register-prompt { margin-top: 16px; text-align: center; } .register-prompt button { border: 0; padding: 0 8px; background: transparent; color: #00aeec; }
.upload-panel { width: 240px; padding: 8px 10px; }
.upload-options { display: flex; height: 40.875px; }
.upload-options a { display: flex; flex: 1; align-items: center; justify-content: center; flex-direction: column; gap: 4px; font-size: 12px; color: #61666d; }
.upload-options .panel-icon { width: 26px; height: 26px; }
.upload-options a:hover { color: #00aeec; }
.upload-feature { display: flex; align-items: flex-start; justify-content: center; flex-direction: column; height: 52px; margin-top: 10px; padding: 0 14px; border-radius: 6px; background: linear-gradient(110deg,#f9eafa,#eae8ff); color: #7d50ba; }
.upload-feature span { font-size: 12px; }
.creator-feature { margin-top: 12px; background: linear-gradient(110deg,#e6f8ff,#e9efff); color: #3786ae; }

</style>
