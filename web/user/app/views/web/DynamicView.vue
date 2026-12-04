<script setup lang="ts">
const { $biliSiteHref, $biliSiteNavigate } = useNuxtApp()
import { getSessionUser, hasAuthSession } from '@/utils/auth.ts'
import { safeStorage } from '@/utils/safeStorage'
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ArrowLeft, ArrowRight } from '@element-plus/icons-vue'

import { dynamicApi } from '@/api/dynamic.ts'
import { useUserStore } from '@/stores/user.ts'
import { ElMessage } from 'element-plus'
import { refreshUserWithNotify } from '@/utils/expNotify.ts'
import api from '@/api/client'
import { searchApi } from '@/api/search.ts'
import DynamicPublishPanel from '@/components/DynamicPublishPanel.vue'
import DynamicCard from '@/components/DynamicCard.vue'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const currentUser = computed(() => userStore.userInfo || {})

const publishPanelRef = ref(null)

const followingUsers = ref([
  { id: null, name: '全部动态', avatar: '', isAll: true }
])
const selectedUserId = ref(null)
const myStats = ref({})

const dynamicList = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const hasMore = ref(true)
const loading = ref(false)

// 虚拟滚动
const scrollContainer = ref(null)

const followingBarRef = ref(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

const updateFollowingArrows = () => {
  const el = followingBarRef.value
  if (!el) return
  canScrollLeft.value = el.scrollLeft > 0
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 1
}

const scrollFollowing = (dir: number) => {
  const el = followingBarRef.value
  if (!el) return
  el.scrollBy({ left: dir * el.clientWidth * 0.6, behavior: 'smooth' })
  setTimeout(updateFollowingArrows, 300)
}

const hotSearchList = ref([])

const fetchHotSearch = async () => {
  try {
    const response = await searchApi.getHotSearch()
    if (Array.isArray(response)) {
      hotSearchList.value = response.map(item => ({
        rank: item.rank,
        title: item.keyword,
        hot: item.rank <= 3 ? '热' : (item.rank <= 5 ? '新' : ''),
        color: item.rank <= 3 ? '#0089bc' : '#00a1d6'
      }))
    } else if (response && response.code === 200 && response.data) {
      hotSearchList.value = response.data.map(item => ({
        rank: item.rank,
        title: item.keyword,
        hot: item.rank <= 3 ? '热' : (item.rank <= 5 ? '新' : ''),
        color: item.rank <= 3 ? '#0089bc' : '#00a1d6'
      }))
    }
  } catch (error) {
    console.error('获取热搜榜失败:', error)
    hotSearchList.value = []
  }
}

const handlePublish = async (payload) => {
  try {
    const formData = new FormData()
    formData.append('content', payload.content)
    if (payload.refVideoId) {
      formData.append('refVideoId', payload.refVideoId)
    }
    payload.images.forEach((file) => {
      formData.append('images', file)
    })
    const res = await dynamicApi.publishDynamic(formData)
    if (res.code === 200) {
      ElMessage.success('发布成功')
      refreshUserWithNotify()
      publishPanelRef.value?.reset()
      await fetchDynamics()
    } else {
      ElMessage.error(res.message || '发布失败')
    }
  } catch (error) {
    ElMessage.error('发布失败：' + error.message)
  }
}

const fetchMyStats = async () => {
  try {
    const currentUserId = userStore.userInfo?.id
    if (!currentUserId) return
    const res = await api.get(`/user/${currentUserId}`)
    if (res.code === 200 && res.data) {
      myStats.value = res.data
    }
  } catch (error) {
    console.error('获取个人统计失败:', error)
  }
}

const fetchFollowingUsers = async () => {
  try {
    const currentUserId = userStore.userInfo?.id
    if (!currentUserId) {
      return
    }
    const res = await api.get(`/follow/user/${currentUserId}/following`)
    if (res.code === 200 && res.data) {
      followingUsers.value = [
        { id: null, name: '全部动态', avatar: '', isAll: true },
        ...res.data.map(user => ({
          id: user.id,
          name: user.nickname || user.username,
          avatar: user.avatar
        }))
      ]
    }
  } catch (error) {
    if (error.response?.status !== 404) {
      console.error('获取关注列表失败:', error)
    }
  }
}

const fetchDynamics = async () => {
  if (loading.value) return
  loading.value = true

  try {
    let res
    if (selectedUserId.value === null) {
      res = await dynamicApi.getFollowingDynamics(currentPage.value, pageSize.value)
    } else {
      res = await dynamicApi.getFollowingDynamics(currentPage.value, pageSize.value, selectedUserId.value)
    }

    const data = Array.isArray(res) ? res : res?.data
    const list = data?.list || data || []
    const mappedList = list.map(item => ({
      ...item,
      stats: {
        shareCount: item.shareCount || 0,
        commentCount: item.commentCount || 0,
        likeCount: item.likeCount || 0,
        isLiked: item.isLiked || false
      }
    }))
    if (currentPage.value === 1) {
      dynamicList.value = mappedList
    } else {
      dynamicList.value.push(...mappedList)
    }
    hasMore.value = list.length === pageSize.value
  } catch (error) {
    console.error('获取动态失败:', error)
  } finally {
    loading.value = false
  }
}

const selectUser = (userId) => {
  selectedUserId.value = userId
  currentPage.value = 1
  dynamicList.value = []
  fetchDynamics()
}

const loadMore = () => {
  if (hasMore.value && !loading.value) {
    currentPage.value++
    fetchDynamics()
  }
}

const handleLike = async (item) => {
  try {
    if (!item.stats) {
      item.stats = {
        isLiked: false,
        likeCount: 0
      }
    }

    if (item.stats.isLiked) {
      const res = await dynamicApi.unlikeDynamic(item.id)
      if (res.code === 200) {
        if (res.data) {
          item.stats.isLiked = res.data.isLiked ?? false
          item.stats.likeCount = res.data.likeCount ?? Math.max(0, item.stats.likeCount - 1)
        } else {
          item.stats.isLiked = false
          item.stats.likeCount = Math.max(0, item.stats.likeCount - 1)
        }
        ElMessage.success('取消点赞成功')
      } else {
        ElMessage.error(res.message || '取消点赞失败')
      }
    } else {
      const res = await dynamicApi.likeDynamic(item.id)
      if (res.code === 200) {
        if (res.data) {
          item.stats.isLiked = res.data.isLiked ?? true
          item.stats.likeCount = res.data.likeCount ?? item.stats.likeCount + 1
        } else {
          item.stats.isLiked = true
          item.stats.likeCount = item.stats.likeCount + 1
        }
        ElMessage.success('点赞成功')
      } else {
        ElMessage.error(res.message || '点赞失败')
      }
    }
  } catch (error) {
    console.error('点赞操作失败:', error)
    ElMessage.error('操作失败')
  }
}

const handleForward = async (item) => {
  try {
    const res = await dynamicApi.shareDynamic(item.id)
    if (res.code === 200) {
      item.shareCount++
      ElMessage.success('分享成功')
    }
  } catch (error) {
    ElMessage.error('分享失败')
  }
}

const toggleComment = (item) => {
  item.showComments = !item.showComments
}

const goToUserProfile = (userId) => {
  $biliSiteNavigate('space', `/${userId}`)
}

const goToUserFollowing = (userId) => {
  $biliSiteNavigate('space', `/${userId}/fans/follow`)
}

const goToUserFollowers = (userId) => {
  $biliSiteNavigate('space', `/${userId}/fans/fans`)
}

const goToUserDynamic = (userId) => {
  $biliSiteNavigate('space', `/${userId}/dynamic`)
}

const goToVideo = (videoId) => {
  $biliSiteNavigate('www', `/video/${videoId}`)
}

const goToManuscript = (manuscriptId) => {
  $biliSiteNavigate('www', `/video/${manuscriptId}`)
}

const goToSearch = (keyword) => {
  router.push(`/search?keyword=${encodeURIComponent(keyword)}`)
}

const initUserInfo = () => {
  if (!hasAuthSession()) return

  let user = null
  const userData = safeStorage.getItem('user')
  if (userData) {
    try {
      user = JSON.parse(userData)
    } catch (error) {
      console.error('解析用户信息失败:', error)
    }
  }
  // Cookie 登录态(query 里是 user_info cookie)优先级更高，localStorage 兜底
  const sessionUser = getSessionUser()
  if (sessionUser?.id) {
    user = { ...user, ...sessionUser }
  }
  if (!user) return
  if (!user.id && user.user_id) {
    user.id = user.user_id
  }
  userStore.setUserInfo(user)
  userStore.setLoginStatus(true)
}

onMounted(() => {
  initUserInfo()
  fetchFollowingUsers()
  fetchMyStats()
  fetchDynamics()
  fetchHotSearch()
})
</script>

<template>
  <div class="dynamic-page">
    <div class="dynamic-container">
      <aside class="left-sidebar">
        <div class="user-card" v-if="userStore.isLoggedIn && currentUser.id">
          <div class="my-info-header">
            <div class="user-avatar-section" @click="goToUserProfile(currentUser.id)">
              <img loading="lazy" decoding="async" :src="currentUser.avatar || 'https://api.dicebear.com/7.x/avataaars/svg?seed=default'" alt="头像" class="user-avatar">
            </div>
            <div class="my-info-name">
              <div class="user-name" @click="goToUserProfile(currentUser.id)">{{ currentUser.nickname || currentUser.username }}</div>
              <div class="user-level" v-if="currentUser.level">LV{{ currentUser.level }}</div>
            </div>
          </div>
          <div class="user-stats">
            <div class="stat-item" @click="goToUserFollowing(currentUser.id)">
              <div class="stat-value">{{ myStats.followingCount ?? currentUser.followingCount ?? 0 }}</div>
              <div class="stat-label">关注</div>
            </div>
            <div class="stat-item" @click="goToUserFollowers(currentUser.id)">
              <div class="stat-value">{{ myStats.followerCount ?? currentUser.followerCount ?? 0 }}</div>
              <div class="stat-label">粉丝</div>
            </div>
            <div class="stat-item" @click="goToUserDynamic(currentUser.id)">
              <div class="stat-value">{{ myStats.dynamicCount || 0 }}</div>
              <div class="stat-label">动态</div>
            </div>
          </div>
        </div>
      </aside>

      <main class="main-content">
        <DynamicPublishPanel
          ref="publishPanelRef"
          @publish="handlePublish"
        />

        <div class="following-users-wrap">
          <button
            class="following-arrow following-arrow-left"
            :class="{ disabled: !canScrollLeft }"
            @click="scrollFollowing(-1)"
          >
            <el-icon><ArrowLeft /></el-icon>
          </button>
          <div
            class="following-users-bar"
            ref="followingBarRef"
            @scroll="updateFollowingArrows"
          >
            <div
              v-for="user in followingUsers"
              :key="user.id || 'all'"
              :class="['following-user-item', { active: selectedUserId === user.id }]"
              @click="selectUser(user.id)"
            >
              <img loading="lazy" decoding="async" v-if="user.avatar" :src="user.avatar" :alt="user.name" class="following-avatar">
              <div v-else class="following-avatar default-avatar">全</div>
              <span class="following-name">{{ user.name }}</span>
            </div>
          </div>
          <button
            class="following-arrow following-arrow-right"
            :class="{ disabled: !canScrollRight }"
            @click="scrollFollowing(1)"
          >
            <el-icon><ArrowRight /></el-icon>
          </button>
        </div>

        <div class="dynamic-list" ref="scrollContainer">
          <div
            v-for="item in dynamicList"
            :key="item.id"
          >
            <DynamicCard
              :item="item"
              @like="handleLike"
              @forward="handleForward"
              @toggle-comment="toggleComment"
              @go-to-user="goToUserProfile"
              @go-to-manuscript="goToManuscript"
            />
          </div>

          <div v-if="hasMore" class="load-more" @click="loadMore">
            <span v-if="!loading">加载更多</span>
            <span v-else>加载中...</span>
          </div>

          <div v-if="!loading && dynamicList.length === 0" class="empty-state">
            暂无动态
          </div>
        </div>
      </main>

      <aside class="right-sidebar">
        <div class="ad-banner">
          <img loading="lazy" decoding="async" src="https://picsum.photos/300/150?random=ad" alt="广告">
          <div class="ad-overlay">
            <div class="ad-title">社区中心</div>
          </div>
        </div>

        <div class="hot-search-card">
          <div class="hot-search-header">
            <span class="hot-search-title">热搜</span>
          </div>
          <div class="hot-search-list">
            <div v-for="item in hotSearchList" :key="item.rank" class="hot-search-item" @click="goToSearch(item.title)">
              <span :class="['hot-rank', { 'top-three': item.rank <= 3 }]">{{ item.rank }}</span>
              <span class="hot-title">{{ item.title }}</span>
              <span v-if="item.hot" class="hot-tag" :style="{ backgroundColor: item.color }">{{ item.hot }}</span>
            </div>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.dynamic-page {
  min-height: 100vh;
  /* B站 t.bilibili.com 背景层 .bgc 底色（computed-style 抓取值 rgb(211,233,232)） */
  background-color: #d3e9e8;
  padding-top: 64px;
}

.dynamic-container {
  max-width: 1330px;
  margin: 0 auto;
  display: flex;
  gap: 12px;
  padding: 8px 0 0;
}

.left-sidebar {
  width: 264px;
  flex-shrink: 0;
}

/* .bili-dyn-my-info：264×144 pad 20 16 bg#fff r6 */
.user-card {
  background: #fff;
  border-radius: 6px;
  padding: 20px 16px;
  box-shadow: none;
}

/* __header：232×48 flex，avatar 48 mr8 + info */
.my-info-header {
  display: flex;
  align-items: center;
  margin-bottom: 17px;
}

.user-avatar-section {
  position: relative;
  flex-shrink: 0;
  margin-right: 8px;
  cursor: pointer;
}

/* B站 avatar 48×48 圆形 */
.user-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  object-fit: cover;
  display: block;
}

.my-info-name {
  min-width: 0;
}

/* info__name：15/600 #18191c */
.user-name {
  font-size: 15px;
  font-weight: 600;
  line-height: 20px;
  color: #18191c;
  cursor: pointer;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-level {
  display: inline-block;
  margin-top: 2px;
  background: linear-gradient(135deg, #00a1d6, #feca57);
  color: #fff;
  font-size: 11px;
  padding: 0 6px;
  border-radius: 8px;
  font-weight: 600;
  line-height: 16px;
}

/* __stats：232×39，三列均分 */
.user-stats {
  display: flex;
  justify-content: space-between;
}

.stat-item {
  cursor: pointer;
  transition: opacity 0.3s;
  text-align: center;
  width: 40px;   /* 对齐 B站 .bili-dyn-my-info__stats item 宽 40px（原无宽 26，间距 103 vs B站 96） */
}

/* item-num：15/600/20 #18191c */
.stat-value {
  font-size: 15px;
  font-weight: 600;
  line-height: 20px;
  color: #18191c;
}

/* item-desc：13/400/17 #9499a0 */
.stat-label {
  font-size: 13px;
  font-weight: 400;
  line-height: 17px;
  color: #9499a0;
  margin-top: 2px;
}

.main-content {
  flex: none;   /* 对齐 B站 宽三栏中栏固定 724px（原 flex:1 会吃掉右栏缩小的空余 → 817 偏宽） */
  width: 724px;
  min-width: 0;
}

/* 窄屏折叠（对齐 B站：<1320px 三栏 194/556/180，左栏折叠、中栏固定 556、右栏 180） */
@media (max-width: 1320px) {
  .left-sidebar {
    width: 194px;
  }
  .main-content {
    flex: none;
    width: 556px;
  }
  .right-sidebar {
    width: 180px !important;   /* !important：媒体查询块在 .right-sidebar 定义前，被 225 覆盖 */
  }
}

.following-users-wrap {
  position: relative;
  background: #fff;
  border-radius: 6px;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  box-shadow: none;
}

.following-users-bar {
  flex: 1;
  min-width: 0;
  display: flex;
  gap: 6px;
  /* B站 .bili-dyn-up-list__window：pad 9px 0 10px */
  padding: 9px 0 10px;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.following-users-bar::-webkit-scrollbar {
  display: none;
}

.following-arrow {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  margin: 0 8px;
  border: none;
  border-radius: 50%;
  background: #fff;
  color: #61666d;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  transition: background-color 0.3s, color 0.3s;
}

.following-arrow:hover {
  background: #00aeec;
  color: #fff;
}

.following-arrow.disabled {
  color: #c0c4cc;
  cursor: not-allowed;
  pointer-events: none;
}

/* B站 .bili-dyn-up-list__item：68×100 pad 8px 0 0 mr6 flex-column 居中 */
.following-user-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 68px;
  padding: 8px 0 0;
  margin-right: 6px;
  cursor: pointer;
  flex-shrink: 0;
}

.following-user-item.active .following-avatar {
  border-color: #00aeec;
}

/* B站 头像 48 圆 + 1px margin = 50 槽 */
.following-avatar {
  width: 48px;
  height: 48px;
  margin: 1px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid transparent;
  transition: border-color 0.3s;
}

.default-avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f1f2f3;
  color: #61666d;
  font-size: 14px;
  font-weight: 600;
}

/* B站 名称 52×18 fs13/400/18 #00aeec mt4 */
.following-name {
  font-size: 13px;
  font-weight: 400;
  line-height: 18px;
  color: #00aeec;
  margin-top: 4px;
  max-width: 60px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dynamic-list {
  display: flex;
  flex-direction: column;
  gap: 8px;   /* 对齐 B站 动态卡垂直间距 8px（原 16px） */
  padding-bottom: 40px;
}

.load-more {
  text-align: center;
  padding: 16px;
  color: #00aeec;
  cursor: pointer;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: #9499a0;
}

.right-sidebar {
  width: 225px;   /* 对齐 B站 宽三栏右栏（原 318px 偏宽） */
  flex-shrink: 0;
}

.ad-banner {
  position: relative;
  border-radius: 6px;
  overflow: hidden;
  margin-bottom: 8px;
}

.ad-banner img {
  width: 100%;
  height: 150px;
  object-fit: cover;
}

.ad-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(0, 174, 236, 0.8), rgba(0, 174, 236, 0.6));
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.ad-title {
  font-size: 24px;
  font-weight: 700;
}

.ad-subtitle {
  font-size: 14px;
  margin-top: 8px;
  padding: 4px 12px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 12px;
}

.hot-search-card {
  background: #fff;
  border-radius: 6px;
  padding: 16px;
}

.hot-search-header {
  margin-bottom: 8px;
}

.hot-search-title {
  font-size: 16px;
  font-weight: 600;
  color: #18191c;
}

.hot-search-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.hot-search-item {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
}

.hot-rank {
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  color: #9499a0;
  background: #f1f2f3;
  border-radius: 4px;
}

.hot-rank.top-three {
  color: #fff;
  background: #0089bc;
}

.hot-title {
  flex: 1;
  font-size: 14px;
  color: #18191c;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hot-tag {
  font-size: 10px;
  color: #fff;
  padding: 2px 6px;
  border-radius: 4px;
}




</style>
