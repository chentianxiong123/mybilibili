<template>
  <div class="download-center">
    <HeaderBar :is-fix-header-bar="true" :full-navigation="true" />
    <div class="navigation-spacer" aria-hidden="true"></div>

    <main>
      <section class="hero-stage" aria-labelledby="download-title">
        <div class="hero-copy-texture" aria-hidden="true">
          <span v-for="item in 8" :key="item">mybilibili · 一起看见更多</span>
        </div>
        <div class="hero-inner">
          <div class="device-preview" aria-label="mybilibili 客户端界面预览">
            <div class="phone-frame">
              <div class="phone-speaker"></div>
              <div class="phone-screen">
                <div class="phone-status"><span>09:41</span><span>●●● ▰</span></div>
                <div class="phone-toolbar">
                  <img class="phone-logo" src="@/assets/site/img/logo-pink.png" alt="mybilibili">
                  <span class="phone-search"><i></i></span>
                  <span class="phone-bubble">•••</span>
                </div>
                <div class="phone-tabs"><b>推荐</b><span>热门</span><span>影视</span><span>追番</span></div>
                <div class="preview-feature">
                  <span class="preview-play" aria-hidden="true">▶</span>
                  <span class="preview-caption">发现喜欢的内容</span>
                </div>
                <div class="preview-feed" aria-hidden="true">
                  <div class="preview-card preview-card--blue"><i></i><span></span><span></span></div>
                  <div class="preview-card preview-card--pink"><i></i><span></span><span></span></div>
                  <div class="preview-card preview-card--gold"><i></i><span></span><span></span></div>
                  <div class="preview-card preview-card--violet"><i></i><span></span><span></span></div>
                </div>
                <div class="phone-bottom"><i></i><i></i><i></i><i></i><i></i></div>
              </div>
            </div>
            <div class="phone-sticker" aria-hidden="true">一起看</div>
          </div>

          <div class="download-panel">
            <div class="panel-wordmark">
              <img src="@/assets/site/img/logo-pink.png" alt="mybilibili">
              <div class="wordmark-caption">在不同设备，继续享受喜欢的内容</div>
            </div>
            <div class="download-options">
              <a class="web-entry" href="/" target="_blank" rel="noopener noreferrer" aria-label="打开 mybilibili 网页版">
                <img src="@/assets/site/img/logo-pink.png" alt="">
                <span class="web-entry-title">网页版</span>
                <span class="web-entry-subtitle">无需安装 · 即刻体验</span>
                <span class="web-entry-action">打开网页 <span aria-hidden="true">↗</span></span>
              </a>
              <div class="platform-grid" role="group" aria-label="选择客户端平台">
                <button
                  v-for="platform in downloadPlatforms"
                  :key="platform.id"
                  type="button"
                  class="platform-choice"
                  :class="{ selected: selectedPlatform === platform.id }"
                  :aria-pressed="selectedPlatform === platform.id"
                  :aria-label="`${platform.label}，${platform.description}，安装包暂未发布`"
                  @click="selectedPlatform = platform.id"
                >
                  <svg v-if="platform.icon === 'android'" class="platform-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7.2 8.1 5.5 5.3m11.3 2.8 1.7-2.8M6 9.4h12v8.1a1.5 1.5 0 0 1-1.5 1.5h-9A1.5 1.5 0 0 1 6 17.5V9.4Zm3 9.6v2m6-2v2M3.8 10.3v6m16.4-6v6M8 9.1a4 4 0 0 1 8 0" /></svg>
                  <svg v-else-if="platform.icon === 'apple'" class="platform-icon platform-icon--fill" viewBox="0 0 24 24" aria-hidden="true"><path d="M16.5 12.6c0-2 1.6-3 1.7-3.1a3.7 3.7 0 0 0-2.9-1.6c-1.2-.1-2.3.7-2.9.7s-1.5-.7-2.5-.7a3.9 3.9 0 0 0-3.3 2c-1.4 2.4-.4 6 1 8 .7 1 1.4 2 2.4 2s1.3-.7 2.5-.7 1.6.7 2.6.7 1.7-1 2.3-2c.6-.9.9-1.8 1-1.9-.1 0-1.9-.8-1.9-3.4ZM14.5 6.5a3.6 3.6 0 0 0 .8-2.6 3.8 3.8 0 0 0-2.4 1.2 3.4 3.4 0 0 0-.8 2.5 3.1 3.1 0 0 0 2.4-1.1Z" /></svg>
                  <svg v-else-if="platform.icon === 'windows'" class="platform-icon platform-icon--fill" viewBox="0 0 24 24" aria-hidden="true"><path d="M2.5 4.2 10.3 3v8.1H2.5V4.2Zm9.2-1.4L21.5 1v10.1H11.7V2.8ZM2.5 12.7h7.8v8.2l-7.8-1.2v-7Zm9.2 0h9.8v10.1l-9.8-1.7V12.7Z" /></svg>
                  <svg v-else-if="platform.icon === 'car'" class="platform-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m4 12 1.6-4.3A2.5 2.5 0 0 1 8 6h8a2.5 2.5 0 0 1 2.4 1.7L20 12l1.2 1.4v4.1h-2v1.2h-2v-1.2H6.8v1.2h-2v-1.2h-2v-4.1L4 12Zm1.2 0h13.6l-1.2-3.5a.7.7 0 0 0-.7-.5H7.1a.7.7 0 0 0-.7.5L5.2 12Zm.3 3.5a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4Zm13 0a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4Z" /></svg>
                  <svg v-else class="platform-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18v12H3V5Zm2 2v8h14V7H5Zm4 12h6m-3-2v2" /><path d="m10 9 5 2-5 2V9Z" /></svg>
                  <span class="platform-label">{{ platform.label }}</span>
                  <span class="platform-state">暂未发布</span>
                </button>
              </div>
            </div>
            <div class="release-status" role="status" aria-live="polite">
              <span class="status-indicator" aria-hidden="true"></span>
              <span><strong>{{ currentPlatform.label }}</strong> · {{ downloadAvailability.statusText }}</span>
            </div>
          </div>
        </div>
        <svg class="hero-cloudline" viewBox="0 0 1920 150" preserveAspectRatio="none" aria-hidden="true">
          <path d="M0 76C68 66 115 77 160 102c32-63 90-87 147-71 49 14 72 51 92 94 44-43 109-61 165-41 42 15 64 45 87 74 54-47 114-70 176-55 42 10 78 34 112 57 66-36 139-42 203-20 29 10 56 25 82 41 67-38 139-48 206-24 23 8 45 20 65 33 61-51 129-77 203-60 43 10 77 31 111 56 36-74 97-112 168-104 59 7 103 41 143 89V150H0Z" fill="white" />
        </svg>
      </section>

      <section class="community-section" aria-labelledby="community-heading">
        <h2 id="community-heading">关注我们</h2>
        <span class="heading-underline" aria-hidden="true"></span>
        <div class="community-list">
          <article class="community-item">
            <div class="community-mark community-mark--weibo" aria-hidden="true">＠</div>
            <div><h3>官方微博</h3><p>关注 mybilibili 最新动态</p></div>
          </article>
          <article class="community-item">
            <div class="community-mark community-mark--group" aria-hidden="true">群</div>
            <div><h3>安卓用户讨论群</h3><p>交流使用体验与建议</p></div>
          </article>
          <article class="community-item">
            <div class="community-mark community-mark--group" aria-hidden="true">群</div>
            <div><h3>iOS 用户讨论群</h3><p>交流使用体验与建议</p></div>
          </article>
          <article class="community-item">
            <div class="community-mark community-mark--group" aria-hidden="true">群</div>
            <div><h3>TV 用户讨论群</h3><p>交流使用体验与建议</p></div>
          </article>
          <article class="community-item">
            <div class="community-mark community-mark--group" aria-hidden="true">群</div>
            <div><h3>PC 客户端用户</h3><p>交流使用体验与建议</p></div>
          </article>
        </div>
        <p class="community-note">客户端安装包尚未发布，网页版可直接使用。</p>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import { downloadAvailability, downloadPlatforms, getDownloadPlatform } from '@/utils/downloadCenter'
import type { DownloadPlatformId } from '@/utils/downloadCenter'

const selectedPlatform = ref<DownloadPlatformId>('android')
const currentPlatform = computed(() => getDownloadPlatform(selectedPlatform.value))
</script>

<style scoped>
:global(html:has(.download-center)),
:global(body:has(.download-center)) {
  width: 100%;
  min-width: 0 !important;
}

.download-center {
  min-height: 100vh;
  overflow: hidden;
  color: #212121;
  background: #fff;
  font-family: "Microsoft Yahei", tahoma, arial, "Hiragino Sans GB", 宋体, sans-serif;
  font-size: 16px;
  line-height: normal;
}

.navigation-spacer {
  height: 56px;
}

:deep(.header-bar) {
  height: 56px;
}

:deep(.header-bar .entry-title),
:deep(.header-bar .default-entry),
:deep(.header-bar .download-entry) {
  height: 56px;
  line-height: 56px;
}

.hero-stage {
  position: relative;
  height: 689px;
  overflow: hidden;
  isolation: isolate;
  background: #fb7e9e;
}

.hero-stage::before {
  position: absolute;
  z-index: -1;
  inset: 0;
  content: "";
  background:
    radial-gradient(ellipse at 76% 96%, rgba(255, 197, 211, .72) 0 16%, transparent 16.2%),
    radial-gradient(ellipse at 20% 105%, rgba(255, 181, 201, .6) 0 24%, transparent 24.2%),
    linear-gradient(135deg, #ff8aa6 0%, #f87599 56%, #fb7e9e 100%);
}

.hero-copy-texture {
  position: absolute;
  inset: 18px 0 auto;
  display: flex;
  justify-content: space-around;
  overflow: hidden;
  height: 390px;
  color: rgba(255, 255, 255, .11);
  font-size: 48px;
  font-weight: 700;
  line-height: 1.7;
  pointer-events: none;
  user-select: none;
  white-space: nowrap;
}

.hero-copy-texture span:nth-child(even) {
  margin-top: 100px;
}

.hero-inner {
  position: relative;
  z-index: 1;
  display: flex;
  width: min(1160px, calc(100% - 48px));
  height: 100%;
  margin: 0 auto;
  padding-top: 60px;
  box-sizing: border-box;
}

.device-preview {
  position: relative;
  flex: 0 0 575px;
  height: 800px;
  overflow: hidden;
}

.phone-frame {
  position: relative;
  width: 350px;
  height: 680px;
  margin: 7px 0 0 8px;
  padding: 9px;
  box-sizing: border-box;
  border: 3px solid rgba(255, 255, 255, .92);
  border-radius: 43px;
  background: #171923;
  box-shadow: 0 17px 42px rgba(115, 27, 59, .3), inset 0 0 0 2px rgba(17, 21, 31, .75);
  transform: rotate(-1.3deg);
}

.phone-speaker {
  position: absolute;
  z-index: 2;
  top: 10px;
  left: 50%;
  width: 64px;
  height: 14px;
  border-radius: 0 0 10px 10px;
  background: #171923;
  transform: translateX(-50%);
}

.phone-screen {
  height: 100%;
  overflow: hidden;
  border-radius: 31px;
  background: #fff;
}

.phone-status {
  display: flex;
  justify-content: space-between;
  padding: 22px 18px 7px;
  color: #24252b;
  font: 600 11px/1 Arial, sans-serif;
}

.phone-toolbar {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 43px;
  padding: 0 14px;
}

.phone-logo {
  width: 78px;
  height: 22px;
  object-fit: contain;
}

.phone-search {
  flex: 1;
  height: 25px;
  border-radius: 16px;
  background: #f2f3f5;
}

.phone-search i {
  display: block;
  width: 11px;
  height: 11px;
  margin: 7px 0 0 8px;
  border: 1.5px solid #a6a9b0;
  border-radius: 50%;
}

.phone-bubble {
  color: #9298a1;
  font-size: 15px;
  letter-spacing: 1px;
}

.phone-tabs {
  display: flex;
  justify-content: space-around;
  align-items: center;
  height: 37px;
  border-bottom: 1px solid #f4f4f5;
  color: #676b72;
  font-size: 12px;
}

.phone-tabs b {
  position: relative;
  color: #fb7299;
  font-weight: 600;
}

.phone-tabs b::after {
  position: absolute;
  right: 1px;
  bottom: -9px;
  left: 1px;
  height: 2px;
  border-radius: 2px;
  background: #fb7299;
  content: "";
}

.preview-feature {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 195px;
  margin: 10px 10px 9px;
  overflow: hidden;
  border-radius: 8px;
  background:
    radial-gradient(circle at 74% 19%, rgba(255, 230, 176, .9) 0 7%, transparent 7.5%),
    radial-gradient(ellipse at 52% 113%, #26304b 0 38%, transparent 39%),
    linear-gradient(145deg, #9fc6e8 0%, #5875a4 49%, #3c486c 100%);
}

.preview-feature::after {
  position: absolute;
  right: -10px;
  bottom: 22px;
  left: 35px;
  height: 53px;
  border-radius: 50% 50% 0 0;
  background: linear-gradient(120deg, #273447, #101b2d);
  content: "";
}

.preview-play {
  z-index: 1;
  display: grid;
  width: 46px;
  height: 46px;
  place-items: center;
  padding-left: 3px;
  border-radius: 50%;
  color: #fff;
  background: rgba(24, 31, 50, .42);
  font-size: 16px;
}

.preview-caption {
  position: absolute;
  z-index: 2;
  right: 12px;
  bottom: 12px;
  left: 12px;
  color: #fff;
  font-size: 11px;
  text-shadow: 0 1px 4px rgba(0, 0, 0, .8);
}

.preview-feed {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 9px;
  padding: 0 10px;
}

.preview-card {
  height: 137px;
  overflow: hidden;
  border-radius: 7px;
  background: #f3f4f5;
}

.preview-card i {
  display: block;
  height: 91px;
  background: linear-gradient(145deg, #344e65, #d7a18b 52%, #f1c8ac);
}

.preview-card--pink i { background: linear-gradient(145deg, #332a45, #e397a5 52%, #f0cfbf); }
.preview-card--gold i { background: linear-gradient(145deg, #f4d487, #e28469 48%, #b2c8aa); }
.preview-card--violet i { background: linear-gradient(145deg, #7771a3, #e7b1ba 54%, #e9d9d1); }
.preview-card span {
  display: block;
  width: 83%;
  height: 5px;
  margin: 8px 7px 0;
  border-radius: 3px;
  background: #d5d7db;
}
.preview-card span:last-child { width: 53%; margin-top: 5px; }

.phone-bottom {
  display: flex;
  justify-content: space-around;
  align-items: center;
  height: 40px;
  margin-top: 8px;
  border-top: 1px solid #f1f2f3;
}

.phone-bottom i {
  width: 13px;
  height: 13px;
  border: 2px solid #a4a8ad;
  border-radius: 4px;
}
.phone-bottom i:first-child { border-color: #fb7299; background: #ffe9ef; }

.phone-sticker {
  position: absolute;
  right: 15px;
  bottom: 92px;
  display: grid;
  width: 72px;
  height: 72px;
  place-items: center;
  border: 4px solid rgba(255, 255, 255, .85);
  border-radius: 50%;
  color: #fff;
  background: #73c9e8;
  box-shadow: 0 7px 16px rgba(82, 52, 89, .25);
  font-size: 18px;
  font-weight: 700;
  transform: rotate(9deg);
}

.download-panel {
  flex: 1;
  min-width: 0;
  margin: 65px 0 0 10px;
}

.panel-wordmark {
  display: flex;
  flex-direction: column;
  justify-content: center;
  width: 500px;
  max-width: 100%;
  height: 98px;
  color: white;
}

.panel-wordmark img {
  display: block;
  width: 350px;
  max-width: 82%;
  height: 56px;
  object-fit: contain;
  object-position: left center;
  filter: brightness(0) invert(1);
}

.wordmark-caption {
  margin-top: 5px;
  color: rgba(255, 255, 255, .9);
  font-size: 15px;
  letter-spacing: 5px;
}

.download-options {
  display: grid;
  grid-template-columns: 280px minmax(220px, 1fr);
  align-items: center;
  gap: 20px;
  margin-top: 54px;
}

.web-entry {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 280px;
  height: 280px;
  box-sizing: border-box;
  border: 1px solid rgba(20, 38, 54, .06);
  border-radius: 10px;
  color: #263744;
  background: #fff;
  text-decoration: none;
  transition: transform .2s ease, box-shadow .2s ease;
}

.web-entry:hover {
  box-shadow: 0 12px 30px rgba(76, 30, 50, .16);
  transform: translateY(-3px);
}

.web-entry img {
  width: 100px;
  height: 28px;
  object-fit: contain;
}

.web-entry-title {
  margin-top: 17px;
  color: #222;
  font-size: 25px;
  font-weight: 700;
}

.web-entry-subtitle {
  margin-top: 7px;
  color: #9298a1;
  font-size: 12px;
}

.web-entry-action {
  margin-top: 24px;
  padding: 9px 18px;
  border-radius: 18px;
  color: #fff;
  background: #00a1d6;
  font-size: 13px;
  line-height: 1;
}

.platform-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(105px, 1fr));
  gap: 14px 12px;
}

.platform-choice {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  height: 44px;
  padding: 6px 9px;
  border: 1px solid rgba(255, 255, 255, .35);
  border-radius: 9px;
  color: #fff;
  background: #141414;
  cursor: pointer;
  text-align: left;
  transition: border-color .18s ease, background .18s ease, transform .18s ease;
}

.platform-choice:hover {
  border-color: rgba(255, 255, 255, .8);
  transform: translateY(-1px);
}

.platform-choice.selected {
  border-color: #fff;
  background: #272027;
  box-shadow: 0 0 0 2px rgba(255, 255, 255, .28);
}

.platform-icon {
  flex: 0 0 20px;
  width: 20px;
  height: 20px;
  fill: none;
  stroke: currentColor;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-width: 1.7;
}
.platform-icon--fill { fill: currentColor; stroke: none; }

.platform-label {
  min-width: 0;
  overflow: hidden;
  font-size: 12px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.platform-state {
  display: none;
}

.release-status {
  display: flex;
  align-items: center;
  gap: 9px;
  width: fit-content;
  max-width: 100%;
  margin-top: 16px;
  padding: 8px 12px;
  border: 1px solid rgba(255, 255, 255, .3);
  border-radius: 6px;
  color: rgba(255, 255, 255, .95);
  background: rgba(119, 35, 61, .18);
  font-size: 13px;
}

.release-status strong { color: #fff; }
.status-indicator {
  width: 8px;
  height: 8px;
  flex: 0 0 8px;
  border-radius: 50%;
  background: #ffd166;
  box-shadow: 0 0 0 3px rgba(255, 209, 102, .18);
}

.hero-cloudline {
  position: absolute;
  z-index: 2;
  right: 0;
  bottom: -1px;
  left: 0;
  width: 100%;
  height: 130px;
  pointer-events: none;
}

.community-section {
  position: relative;
  z-index: 3;
  width: min(1280px, calc(100% - 48px));
  margin: 42px auto 0;
  padding-bottom: 48px;
  color: #6d757a;
}

.community-section h2 {
  margin: 0;
  color: #6d757a;
  font-size: 24px;
  font-weight: 700;
  line-height: 30px;
  text-align: center;
}

.heading-underline {
  display: block;
  width: 64px;
  height: 2px;
  margin: 18px auto 44px;
  background: #fb7299;
}

.community-list {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 20px;
}

.community-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
}

.community-mark {
  display: grid;
  width: 60px;
  height: 60px;
  flex: 0 0 60px;
  place-items: center;
  border-radius: 50%;
  color: #fff;
  background: #58b6f4;
  box-shadow: 0 3px 9px rgba(50, 138, 204, .22);
  font-size: 23px;
  font-weight: 700;
}
.community-mark--weibo { background: #ff666e; }
.community-item h3 {
  margin: 1px 0 11px;
  color: #727b82;
  font-size: 13px;
  font-weight: 700;
}
.community-item p {
  margin: 0;
  color: #8a9298;
  font-size: 12px;
  line-height: 1.6;
}
.community-note {
  margin: 28px 0 0;
  color: #a0a7ad;
  font-size: 12px;
  text-align: center;
}

@media (max-width: 1100px) {
  .hero-inner { width: min(960px, calc(100% - 32px)); }
  .device-preview { flex-basis: 44%; }
  .phone-frame { width: min(330px, 88%); height: 640px; }
  .download-panel { margin-left: 0; }
  .download-options { grid-template-columns: minmax(180px, 1fr) minmax(200px, 1fr); gap: 14px; }
  .web-entry { width: 100%; height: 255px; }
  .platform-grid { gap: 9px; }
  .platform-choice { gap: 5px; padding-inline: 6px; }
  .platform-label { font-size: 11px; }
  .community-list { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}

@media (max-width: 700px) {
  :deep(.header-bar) { padding-inline: 12px; }
  :deep(.header-bar .left-entry) { min-width: 0; }
  :deep(.header-bar .default-entry),
  :deep(.header-bar .download-entry),
  :deep(.header-bar .center-search-container),
  :deep(.header-bar .right-entry > :not(.header-avatar-wrap)) { display: none !important; }
  :deep(.header-bar .right-entry) { flex: 0 0 auto; margin-left: auto; }
  .navigation-spacer { height: 56px; }
  .hero-stage { height: auto; min-height: 980px; }
  .hero-inner {
    flex-direction: column-reverse;
    align-items: center;
    width: min(100% - 28px, 460px);
    height: auto;
    padding-top: 28px;
  }
  .download-panel {
    width: 100%;
    margin: 0;
  }
  .panel-wordmark { align-items: center; width: 100%; height: 82px; text-align: center; }
  .panel-wordmark img { width: 230px; height: 39px; object-position: center; }
  .wordmark-caption { margin-top: 4px; font-size: 12px; letter-spacing: 2px; }
  .download-options { grid-template-columns: 1fr; gap: 14px; margin-top: 15px; }
  .web-entry { flex-direction: row; justify-content: flex-start; gap: 10px; width: 100%; height: 76px; padding: 12px 15px; border-radius: 8px; }
  .web-entry img { width: 72px; height: 22px; }
  .web-entry-title { margin: 0; font-size: 15px; white-space: nowrap; }
  .web-entry-subtitle { display: none; }
  .web-entry-action { margin: 0 0 0 auto; padding: 8px 11px; font-size: 12px; white-space: nowrap; }
  .platform-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .platform-choice { height: 42px; }
  .release-status { width: auto; font-size: 12px; }
  .device-preview { flex: none; width: 100%; height: 490px; margin-top: 20px; }
  .phone-frame { width: 255px; height: 488px; margin: 0 auto; padding: 7px; border-radius: 35px; }
  .phone-screen { border-radius: 26px; }
  .phone-status { padding-top: 18px; }
  .phone-toolbar { height: 36px; }
  .phone-tabs { height: 30px; }
  .preview-feature { height: 140px; }
  .preview-card { height: 100px; }
  .preview-card i { height: 62px; }
  .phone-bottom { height: 31px; margin-top: 5px; }
  .phone-sticker { right: 7%; bottom: 30px; width: 60px; height: 60px; font-size: 15px; }
  .hero-cloudline { height: 88px; }
  .community-section { width: calc(100% - 32px); margin-top: 28px; }
  .heading-underline { margin-bottom: 28px; }
  .community-list { grid-template-columns: 1fr 1fr; gap: 22px 12px; }
  .community-item { gap: 9px; }
  .community-mark { width: 44px; height: 44px; flex-basis: 44px; font-size: 17px; }
  .community-item h3 { margin-bottom: 6px; font-size: 12px; }
  .community-item p { font-size: 11px; }
}

@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { scroll-behavior: auto !important; transition-duration: .01ms !important; }
}
</style>
