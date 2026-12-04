<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import PortalStatus from '@/components/portal/PortalStatus.vue'
import PortalVideoCard from '@/components/portal/PortalVideoCard.vue'
import PortalDetail from '@/components/portal/PortalDetail.vue'
import { portalApi, type PortalEntry, type PortalVideo } from '@/api/portal'
import { usePortalResource } from '@/composables/usePortalResource'
import { useAppStore } from '@/stores/app'
import '@/assets/site/css/portal.css'

const { $biliSiteHref } = useNuxtApp()
const store = useAppStore()
const query = ref('')
const keyword = ref('')
const category = ref(0)
const page = ref(1)
const selected = ref<PortalEntry | null>(null)
const featured = ref(0)
const categories = [['全部分类', 0], ['通识科普', 201], ['人文历史', 228], ['社科·法律·心理', 124], ['校园学习', 208]] as const
const courses = usePortalResource<PortalEntry>()
const videos = usePortalResource<PortalVideo>()
const ranking = usePortalResource<PortalVideo>()
const featureVideo = computed(() => videos.list.value[featured.value % Math.max(videos.list.value.length, 1)])
function loadVideos() { return videos.load(() => portalApi.videos('learning', 'newest', page.value, 12, keyword.value, category.value)) }
function loadCourses() { return courses.load(() => portalApi.entries('course', 1, 100)) }
async function search() { keyword.value = query.value.trim(); page.value = 1; featured.value = 0; await loadVideos() }
async function selectCategory(id: number) { category.value = id; await search() }
async function turn(delta: number) { page.value += delta; featured.value = 0; await loadVideos() }
onMounted(() => { loadCourses(); loadVideos(); ranking.load(() => portalApi.videos('learning', 'hot', 1, 5)) })
useHead({ title: '课堂 - mybilibili', htmlAttrs: { class: 'portal-document' } })
</script>

<template>
  <div class="classroom-page portal-page">
    <section class="classroom-hero">
      <HeaderBar :full-navigation="true" />
      <img v-if="featureVideo?.coverUrl" class="hero-photo" :src="featureVideo.coverUrl" alt="">
      <div class="hero-shade" />
      <div class="hero-inner">
        <div class="hero-copy"><p>mybilibili 课堂</p><h1>让每一份好奇<br>都有答案</h1><a v-if="featureVideo" :href="$biliSiteHref('www', `/video/${featureVideo.id}`)">{{ featureVideo.title }}　›</a><span v-else>探索知识，和喜欢的 UP 主一起成长</span></div>
        <div class="learning-entry"><div class="book-art" aria-hidden="true">▥</div><p>探索属于你的课程！</p><a v-if="store.isLogin" :href="$biliSiteHref('www', '/account/history')">继续学习</a><button v-else @click="store.openLogin = true">登录</button><span>{{ store.isLogin ? '从观看记录接着出发' : '登录后同步你的学习记录' }}</span></div>
        <div v-if="videos.list.value.length > 1" class="hero-controls"><button aria-label="上一张" @click="featured = (featured + videos.list.value.length - 1) % videos.list.value.length">‹</button><span>{{ featured + 1 }} / {{ videos.list.value.length }}</span><button aria-label="下一张" @click="featured = (featured + 1) % videos.list.value.length">›</button></div>
      </div>
    </section>
    <main class="classroom-main">
      <nav class="learning-filters" aria-label="学习分类">
        <form class="course-search" @submit.prevent="search"><input v-model="query" aria-label="搜索学习视频" placeholder="搜索学习视频" maxlength="100"><button aria-label="搜索" type="submit">⌕</button></form>
        <button v-for="[name, id] in categories" :key="id" :aria-pressed="category === id" :class="{ active: category === id }" @click="selectCategory(id)">{{ name }}</button>
      </nav>
      <section class="curated-courses"><h2>精选课程</h2><PortalStatus :loading="courses.loading.value" :error="courses.error.value" :empty="!courses.list.value.length" message="本站课程尚未发布，可以先看看下面的免费学习视频" @retry="loadCourses" />
        <div v-if="!courses.loading.value && !courses.error.value" class="course-grid"><button v-for="course in courses.list.value" :key="course.id" class="course-card" @click="selected = course"><div class="course-cover"><img v-if="course.coverUrl" :src="course.coverUrl" :alt="course.title"><span v-else aria-hidden="true">学</span></div><h3>{{ course.title }}</h3><p>{{ course.summary }}</p><span class="free">免费学习</span></button></div>
      </section>
      <div class="learning-columns">
        <section class="learning-feed"><div class="section-heading"><h2>{{ keyword ? `“${keyword}”的搜索结果` : '猜你想学' }}</h2><span>{{ videos.total.value }} 个学习视频</span></div>
          <PortalStatus :loading="videos.loading.value" :error="videos.error.value" :empty="!videos.list.value.length" message="没有找到相关学习视频，换个分类或关键词试试" @retry="loadVideos" />
          <div v-if="!videos.loading.value && !videos.error.value" class="learning-grid"><PortalVideoCard v-for="video in videos.list.value" :key="video.id" :video="video" :learning="true" :href="$biliSiteHref('www', `/video/${video.id}`)" /></div>
          <nav v-if="videos.total.value > 12" class="pagination" aria-label="学习视频分页"><button :disabled="page === 1 || videos.loading.value" @click="turn(-1)">上一页</button><span>{{ page }} / {{ Math.ceil(videos.total.value / 12) }}</span><button :disabled="page * 12 >= videos.total.value || videos.loading.value" @click="turn(1)">下一页</button></nav>
        </section>
        <aside class="learning-ranking"><h2>学习视频排行榜</h2><p class="rank-note">按本站累计播放量排序</p><PortalStatus :loading="ranking.loading.value" :error="ranking.error.value" :empty="!ranking.list.value.length" message="暂无排行" @retry="ranking.load(() => portalApi.videos('learning', 'hot', 1, 5))" /><a v-for="(video, index) in ranking.list.value" :key="video.id" :href="$biliSiteHref('www', `/video/${video.id}`)" class="rank-item"><b>{{ index + 1 }}</b><img v-if="video.coverUrl" :src="video.coverUrl" alt=""><div><h3>{{ video.title }}</h3><p>{{ video.author }}</p></div></a></aside>
      </div>
    </main>
    <PortalDetail :entry="selected" @close="selected = null"><a v-if="selected?.manuscriptId" class="start-learning" :href="$biliSiteHref('www', `/video/${selected.manuscriptId}`)">开始学习</a></PortalDetail>
  </div>
</template>

<style scoped>
.classroom-page { min-height: 100vh; background: white; color: #18191c; }
.classroom-hero { height: 400px; background: #263b61; position: relative; overflow: hidden; }
.classroom-hero :deep(.header-bar) { position: absolute; z-index: 5; }
.hero-photo { position: absolute; width: 100%; height: 100%; object-fit: cover; opacity: .4; }
.hero-shade { position: absolute; inset: 0; background: linear-gradient(90deg,#162a52d9, #162a5250 65%,#162a5280); }
.hero-inner { max-width: 1286px; height: 100%; margin: auto; position: relative; display: flex; justify-content: space-between; align-items: center; padding-top: 64px; box-sizing: border-box; gap: 36px; }
.hero-copy { color: white; padding: 0 30px; max-width: 800px; }
.hero-copy > p { font-size: 20px; letter-spacing: 4px; }
h1 { font-size: 46px; line-height: 1.3; margin: 12px 0 16px; font-weight: 600; }
.hero-copy > a { display: block; color: white; font-size: 18px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 640px; }
.hero-copy > span { color: #d3e6ff; }
.learning-entry { width: 317px; height: 309px; flex-shrink: 0; margin-top: -14px; padding: 20px 44px; box-sizing: border-box; border-radius: 8px; background: #fffffff0; text-align: center; color: #9499a0; }
.book-art { font-size: 90px; color: #fb7299; line-height: 1.3; transform: rotate(-7deg); }
.learning-entry p { font-size: 14px; margin: 5px 0 20px; }
.learning-entry a,.learning-entry button { display: block; width: 100%; border: 0; color: white; background: #ff5b96; border-radius: 7px; font-size: 16px; padding: 9px; box-sizing: border-box; cursor: pointer; }
.learning-entry > span { display: block; font-size: 13px; margin-top: 14px; }
.hero-controls { position: absolute; bottom: 12px; left: 0; display: flex; align-items: center; gap: 10px; color: white; background: #ffffff30; border-radius: 20px; padding: 2px 8px; font-size: 14px; }
.hero-controls button { border: 0; background: transparent; color: white; font-size: 25px; cursor: pointer; }
.classroom-main { width: min(1286px,calc(100% - 48px)); margin: auto; padding-bottom: 80px; }
.learning-filters { display: flex; gap: 10px; padding: 24px 0 30px; flex-wrap: wrap; }
.learning-filters > button,.course-search { height: 40px; border: 1px solid #f1f2f3; background: #f6f7f8; border-radius: 4px; color: #61666d; padding: 0 16px; font-weight: 600; cursor: pointer; }
.learning-filters > .active { color: #00aeec; background: #e8f8ff; border-color: #b5eaff; }
.course-search { display: flex; align-items: center; padding: 0 12px; box-sizing: border-box; }
.course-search input { width: 160px; background: transparent; border: 0; outline: 0; font-size: 14px; }
.course-search button { border: 0; background: transparent; font-size: 26px; cursor: pointer; }
h2 { font-size: 20px; font-weight: 500; margin: 0 0 20px; }
.curated-courses { margin-bottom: 32px; }
.curated-courses :deep(.portal-status) { min-height: 120px; background: #fafbfc; border-radius: 6px; }
.course-grid { display: grid; grid-template-columns: repeat(6,minmax(0,1fr)); gap: 16px 10px; }
.course-card { border: 0; text-align: left; background: transparent; min-width: 0; cursor: pointer; color: inherit; padding: 0; }
.course-cover { aspect-ratio: 16 / 9; background: #edf5fc; border-radius: 4px; overflow: hidden; display: grid; place-items: center; color: #00aeec; font-size: 32px; }
.course-cover img { width: 100%; height: 100%; object-fit: cover; }
.course-card h3 { margin: 8px 0; font-size: 14px; font-weight: 400; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.course-card p { font-size: 12px; color: #9499a0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.free { color: #00aeb8; display: block; font-size: 14px; margin-top: 10px; }
.learning-columns { display: grid; grid-template-columns: minmax(0,4fr) minmax(240px,2fr); gap: 20px; }
.learning-grid { display: grid; grid-template-columns: repeat(4,minmax(0,1fr)); gap: 24px 10px; }
.section-heading { display: flex; justify-content: space-between; align-items: baseline; }
.section-heading > span,.rank-note { color: #9499a0; font-size: 12px; }
.rank-note { margin: -12px 0 20px; }
.rank-item { display: flex; gap: 10px; margin-bottom: 22px; color: #18191c; }
.rank-item b { align-self: flex-start; width: 18px; line-height: 18px; background: #00afb9; color: white; text-align: center; font-weight: 400; font-size: 12px; }
.rank-item img { width: 112px; height: 63px; object-fit: cover; border-radius: 3px; }
.rank-item div { min-width: 0; flex: 1; }
.rank-item h3 { font-size: 14px; font-weight: 400; line-height: 21px; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; margin: 0; }
.rank-item p { font-size: 12px; color: #9499a0; margin-top: 6px; }
.pagination { display: flex; align-items: center; justify-content: center; gap: 20px; margin-top: 30px; }
.pagination button { border: 1px solid #e3e5e7; background: white; border-radius: 4px; padding: 7px 14px; cursor: pointer; }
button:disabled { opacity: .5; cursor: default; }
.start-learning { background: #fb7299; color: white; border-radius: 6px; padding: 10px 28px; display: inline-block; }
@media(max-width: 1300px) { .hero-inner { margin-inline: 24px; } .hero-copy { min-width: 0; } .hero-copy a { max-width: 100%; } }
@media(max-width: 900px) { .learning-columns { grid-template-columns: 1fr; } .learning-ranking { margin-top: 30px; } .learning-entry { width: 250px; padding-inline: 22px; } .course-grid { grid-template-columns: repeat(3,minmax(0,1fr)); } h1 { font-size: 36px; } }
@media(max-width: 600px) { .learning-entry { display: none; } .learning-grid,.course-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } .hero-copy { padding: 0; } .section-heading { flex-wrap: wrap; margin-bottom: 16px; } .section-heading h2 { margin-bottom: 8px; } }
</style>
