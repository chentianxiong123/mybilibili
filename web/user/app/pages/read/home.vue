<template>
  <div class="read-home">
    <HeaderBar :is-fix-header-bar="true" :light-background="true" :full-navigation="true" />
    <div class="read-main">
      <div class="read-content">
        <div class="read-header">
          <div class="read-title">推荐文章</div>
          <div class="read-search-box">
            <div class="read-search-bar">
              <input
                v-model="keyword"
                class="read-search-input__field"
                type="text"
                placeholder="搜索专栏文章"
                aria-label="搜索专栏文章"
                @keyup.enter="handleSearch"
                />
              <button class="read-search-bar-icon" type="button" aria-label="搜索专栏文章" @click="handleSearch">
                  <svg
                  width="16"
                  height="16"
                  viewBox="0 0 16 16"
                  fill="none"
                  xmlns="http://www.w3.org/2000/svg"
                >
                  <circle cx="7" cy="7" r="5" stroke="#9499a0" stroke-width="1.4" />
                  <path d="M11 11L14 14" stroke="#9499a0" stroke-width="1.4" stroke-linecap="round" />
                </svg>
                </button>
            </div>
          </div>
        </div>

        <div v-if="loading" class="read-loading" role="status">加载中…</div>
        <div v-else-if="error" class="read-empty" role="alert">{{ error }} <button type="button" @click="load">重试</button></div>
        <div v-else-if="!visibleArticles.length" class="read-empty">{{ searchKeyword ? '没有找到相关文章' : '暂无专栏' }}</div>
        <div v-else class="read-feed">
          <div v-for="a in visibleArticles" :key="a.id" class="read-feed-item">
            <NuxtLink class="read-article-item" :to="'/read/cv' + a.id" :title="a.title">
              <div class="read-article-item__left">
                <div class="read-article-item__details">
                  <div class="read-article-item__title">{{ a.title || '无标题' }}</div>
                  <div class="read-article-item__desc">{{ a.summary || '（暂无摘要）' }}</div>
                </div>
                <div class="read-article-item__meta">
                  <div class="read-article-item__author">
                    <div class="read-article-item__avatar">
                      <img v-if="a.author_avatar" :src="a.author_avatar" alt="" />
                    </div>
                    <div class="read-article-item__uname">{{ a.author_name || '佚名' }}</div>
                  </div>
                  <div class="read-article-item__label">{{ a.category_name || a.topics || '日常' }}</div>
                  <div class="read-article-item__stats">
                    <div class="read-article-item__stat read-article-item__stat--view" aria-label="阅读">
                      <svg aria-hidden="true" width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M15.8248 7.31371C14.7738 5.8539 11.679 2 8.00025 2C4.32153 2 1.22673 5.8539 0.175666 7.31371C-0.0579042 7.66407 -0.0579042 8.07281 0.175666 8.42317C1.22673 9.82459 4.32153 13.6785 8.00025 13.6785C11.679 13.6785 14.7738 9.82459 15.8248 8.36477C16.0584 8.07281 16.0584 7.60567 15.8248 7.31371ZM8.00025 10.1749C6.71562 10.1749 5.66455 9.12388 5.66455 7.83924C5.66455 6.55461 6.71562 5.50355 8.00025 5.50355C9.28372 5.50355 10.3359 6.55461 10.3359 7.83924C10.3359 9.12388 9.28372 10.1749 8.00025 10.1749ZM8.00025 4.3357C6.0733 4.3357 4.49671 5.91229 4.49671 7.83924C4.49671 9.76736 6.0733 11.3428 8.00025 11.3428C9.9272 11.3428 11.5038 9.76736 11.5038 7.83924C11.5038 5.91229 9.9272 4.3357 8.00025 4.3357Z" fill="currentColor"></path></svg>
                      <span>{{ fmtNum(a.view_count) }}</span>
                    </div>
                    <div class="read-article-item__stat read-article-item__stat--like" aria-label="点赞">
                      <svg aria-hidden="true" width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M14.4481 4.24591H10.4297L10.5369 2.10279C10.5905 1.62059 10.3761 1.19197 10.0547 0.870499C9.46532 0.334719 8.50092 0.388297 7.96514 0.977655L5.33982 4.24591H5.30763V13.7828H11.9299C13.055 13.7303 13.9659 12.9791 14.2338 11.9076L15.9483 6.2283C16.0554 5.79967 16.0018 5.26389 15.7339 4.88885C15.4125 4.46022 14.9303 4.24591 14.4481 4.24591ZM4.21468 13.7828V4.24591H2.92881C2.60734 4.29949 2.28587 4.35307 1.9644 4.5138C1.37505 4.83527 1 5.47821 1 6.17472V11.9076C1 12.229 1.10716 12.5505 1.26789 12.872C1.58936 13.4624 2.23229 13.8364 2.92881 13.7828H4.21468Z" fill="currentColor"></path></svg>
                      <span>{{ fmtNum(a.like_count) }}</span>
                    </div>
                    <div class="read-article-item__stat read-article-item__stat--comment" aria-label="评论">
                      <svg aria-hidden="true" width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg"><path fill-rule="evenodd" clip-rule="evenodd" d="M14.9941 3C14.9941 1.89543 14.0987 1 12.9941 1H2.99997C1.8954 1 0.999972 1.89543 0.999972 3V10.6618C0.999972 11.7664 1.8954 12.6618 2.99997 12.6618H12.6559L14.9941 15V10.6618V10.6582V3ZM10.3294 5.66472H12.6618V7.99708H10.3294V5.66472ZM9.16324 5.66472H6.83088V7.99708H9.16324V5.66472ZM3.33233 5.66472H5.66469V7.99708H3.33233V5.66472Z" fill="currentColor"></path></svg>
                      <span>{{ fmtNum(a.comment_count) }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="read-article-item__right">
                <div class="read-article-item__cover">
                  <img v-if="a.cover_url" :src="a.cover_url" :alt="a.title || ''" />
                </div>
              </div>
            </NuxtLink>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import { articleApi } from '@/api/article'

useHead({ title: '专栏 - mybilibili', htmlAttrs: { class: 'read-document' }, bodyAttrs: { class: 'read-document' } })
const list = ref<any[]>([])
const loading = ref(false)
const keyword = ref('')
const searchKeyword = ref('')
const error = ref('')
const visibleArticles = computed(() => {
  const query = searchKeyword.value.toLocaleLowerCase()
  return query ? list.value.filter(article => [article.title, article.summary, article.author_name, article.topics].some(value => String(value || '').toLocaleLowerCase().includes(query))) : list.value
})

function fmtNum(n: number) {
  n = n || 0
  if (n >= 10000) return (n / 10000).toFixed(1) + '万'
  return String(n)
}
function handleSearch() {
  searchKeyword.value = keyword.value.trim()
}

async function load() {
  error.value = ''
  loading.value = true
  try {
    const res: any = await articleApi.getFeed(1, 20)
    list.value = res?.data?.list || []
  } catch {
    error.value = '文章加载失败，请重试'
    list.value = []
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>

<style scoped>
/* 对齐 bilibili.com/read/home：680px 居中单列 + 推荐文章头 + 图文信息流 */
.read-home {
  min-height: 100vh;
  padding-top: 64px;
  box-sizing: border-box;
  font-family: -apple-system, BlinkMacSystemFont, "Helvetica Neue", Helvetica, Arial, "Microsoft YaHei", sans-serif;
  background: #fff;
  color: #18191c;
}

.read-main {
  display: flex;
  box-sizing: border-box;
  width: min(680px, calc(100% - 40px));
  padding-top: 30px;
  margin: 0 auto;
}

.read-content {
  width: 100%;
  min-width: 0;
}

/* 头部：推荐文章 + 搜索框 */
.read-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 40px;
}

.read-title {
  font-size: 18px;
  font-weight: 400;
  line-height: 25px;
  color: #18191c;
}

.read-search-box {
  width: 260px;
  height: 40px;
}

.read-search-bar {
  position: relative;
  width: 260px;
  height: 40px;
}

.read-search-input__field {
  display: block;
  box-sizing: border-box;
  width: 100%;
  height: 40px;
  padding: 0 40px 0 16px;
  border: 1px solid #e3e5e7;
  border-radius: 8px;
  outline: none;
  background: transparent;
  color: #18191c;
  font-size: 14px;
}

.read-search-input__field::placeholder {
  color: #9499a0;
}

.read-search-bar-icon {
  position: absolute;
  top: 12px;
  left: 232px;
  display: block;
  width: 16px;
  height: 16px;
  line-height: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: #9499a0;
  font-size: 16px;
  cursor: pointer;
}

/* 信息流 */
.read-feed {
  margin-top: 0;
}

.read-feed-item {
  border-bottom: 1px solid #e3e5e7;
}

.read-article-item {
  display: flex;
  box-sizing: border-box;
  height: 128px;
  padding: 20px 0;
  color: #18191c;
  cursor: pointer;
  text-decoration: none;
}

.read-article-item:hover .read-article-item__title {
  color: #00aeec;
}

.read-article-item__left {
  display: flex;
  flex: 1 1 0%;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.read-article-item__right {
  flex: 0 0 auto;
  margin-left: 20px;
}

.read-article-item__details {
  height: 52px;
}

.read-article-item__title {
  height: 26px;
  overflow: hidden;
  font-size: 20px;
  font-weight: 400;
  line-height: 26px;
  color: #18191c;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.read-article-item__desc {
  height: 22px;
  margin: 4px 0 0;
  overflow: hidden;
  font-size: 12px;
  line-height: 22px;
  color: #9499a0;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.read-article-item__meta {
  display: flex;
  align-items: center;
  height: 24px;
  margin: 12px 0 0;
  font-size: 12px;
  color: #9499a0;
}

.read-article-item__author {
  display: flex;
  align-items: center;
  margin-right: 20px;
}

.read-article-item__avatar {
  width: 24px;
  height: 24px;
  margin-right: 5px;
  border-radius: 50%;
  overflow: hidden;
}

.read-article-item__avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.read-article-item__uname {
  max-width: 120px;
  overflow: hidden;
  font-size: 12px;
  line-height: 16px;
  color: #9499a0;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.read-article-item__label {
  box-sizing: content-box;
  padding: 0 5px;
  margin-right: 25px;
  font-size: 12px;
  line-height: 16px;
  color: #9499a0;
}

.read-article-item__stats {
  display: flex;
  align-items: center;
}

.read-article-item__stat {
  display: flex;
  gap: 7px;
  white-space: nowrap;
  align-items: center;
  margin-right: 25px;
  font-size: 12px;
  line-height: 16px;
  color: #9499a0;
}

.read-article-item__stat:last-child {
  margin-right: 0;
}

.read-article-item__cover {
  width: 117px;
  height: 88px;
  border-radius: 4px;
  overflow: hidden;
  background: #f1f2f3;
}

.read-article-item__cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.read-loading,
.read-empty {
  padding: 60px 0;
  text-align: center;
  color: #9499a0;
}
.read-article-item__stat svg { flex: 0 0 16px; }
.read-search-input__field:focus { border-color: #00aeec; }
.read-home :deep(.header-bar) { box-shadow: 0 2px 4px #00000014; }
.read-home :deep(.header-bar) { min-width: 1100px; }
@media (max-width: 1100px) { .read-home :deep(.header-bar) { left: 0; transform: none; } }
@media (max-width: 600px) {
  .read-search-box, .read-search-bar { width: 200px; }
  .read-search-bar-icon { left: auto; right: 12px; }
  .read-article-item__cover { width: 96px; height: 72px; }
  .read-article-item__right { margin-left: 12px; }
  .read-article-item__title { font-size: 16px; }
  .read-article-item__author { margin-right: 12px; }
  .read-article-item__label { display: none; }
  .read-article-item__stat { margin-right: 8px; gap: 3px; }
  .read-article-item__uname { max-width: 60px; }
}
</style>
