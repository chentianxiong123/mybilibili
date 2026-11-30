<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { profileApi } from '@/api/profile'
import { categoryApi } from '@/api/client'

const props = defineProps({
  userId: {
    type: [String, Number],
    default: null
  },
  isOwnSpace: {
    type: Boolean,
    default: false
  }
})

const loading = ref(true)
const profile = ref<any>(null)
const categoryNames = ref<Record<string, string>>({})

const numberValue = (value: unknown): number => Number(value || 0) || 0

/** 后端画像权重是 map[string]int；兼容数值字符串与缺失字段。 */
const numberMap = (value: unknown): Record<string, number> => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {}
  const result: Record<string, number> = {}
  for (const [key, raw] of Object.entries(value as Record<string, unknown>)) {
    result[key] = numberValue(raw)
  }
  return result
}

/** 老画像没有权重 map，按去重列表顺序给 1，保证仍能展示真实字段。 */
const listWeights = (list: unknown): Record<string, number> => {
  if (!Array.isArray(list)) return {}
  const result: Record<string, number> = {}
  for (const item of list) {
    const key = String(item)
    if (key && key !== 'null' && key !== 'undefined') result[key] = (result[key] || 0) + 1
  }
  return result
}

const topCategories = computed(() => {
  const weights = numberMap(profile.value?.category_weights)
  const source = Object.keys(weights).length
    ? weights
    : listWeights(profile.value?.favorite_categories)
  return Object.entries(source)
    .map(([id, weight]) => ({
      id,
      name: categoryNames.value[String(id)] || `分区 ${id}`,
      weight: numberValue(weight)
    }))
    .sort((a, b) => b.weight - a.weight)
    .slice(0, 8)
})

const topTags = computed(() => {
  const weights = numberMap(profile.value?.tag_weights)
  const source = Object.keys(weights).length ? weights : listWeights(profile.value?.tags)
  return Object.entries(source)
    .map(([name, weight]) => ({ name, weight: numberValue(weight) }))
    .sort((a, b) => b.weight - a.weight)
    .slice(0, 24)
})

const maxTagWeight = computed(() => topTags.value[0]?.weight || 1)
const maxCategoryWeight = computed(() => topCategories.value[0]?.weight || 1)

const watchCount = computed(() => numberValue(profile.value?.watch_count))
const likeCount = computed(() => numberValue(profile.value?.like_count))
const collectCount = computed(() => numberValue(profile.value?.collect_count))
const totalActions = computed(() => watchCount.value + likeCount.value + collectCount.value)

const stats = computed(() => [
  { label: '观看', value: watchCount.value, unit: '次' },
  { label: '点赞', value: likeCount.value, unit: '次' },
  { label: '收藏', value: collectCount.value, unit: '次' },
  { label: '累计行为', value: totalActions.value, unit: '次' }
])

const updatedLabel = computed(() => {
  const raw = profile.value?.updated_at
  if (!raw) return '暂无数据'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return '暂无数据'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
})

const hasProfileData = computed(() => {
  return topCategories.value.length > 0 || topTags.value.length > 0 || totalActions.value > 0
})

const loadCategoryNames = async () => {
  try {
    const res = await categoryApi.getCategoryList()
    const list = Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])
    if (list.length) {
      categoryNames.value = list.reduce<Record<string, string>>((map, item) => {
        map[String(item.id)] = item.name
        return map
      }, {})
    }
  } catch (error) {
    console.error('获取分类名称失败:', error)
  }
}

const fetchProfile = async () => {
  if (!props.userId) {
    loading.value = false
    profile.value = null
    return
  }

  loading.value = true
  try {
    const res = await profileApi.getProfile(props.userId as number)
    profile.value = res.code === 200 ? res.data : null
  } catch (error) {
    console.error('获取画像失败:', error)
    profile.value = null
  } finally {
    loading.value = false
  }
}

watch(
  () => props.userId,
  async () => {
    await Promise.all([loadCategoryNames(), fetchProfile()])
  },
  { immediate: true }
)
</script>

<template>
  <div class="interests-panel">
    <div class="panel-head">
      <div>
        <h2 class="panel-title">兴趣画像</h2>
        <p class="panel-subtitle">
          {{ isOwnSpace ? '基于你的观看、点赞和收藏行为生成' : '基于该用户公开视频互动行为生成' }}
        </p>
      </div>
      <div class="duration-card">
        <span class="duration-label">最近更新</span>
        <strong>{{ updatedLabel }}</strong>
        <span>权重随时间衰减</span>
      </div>
    </div>

    <div v-if="loading" class="loading-state">
      <el-skeleton :rows="8" animated />
    </div>

    <div v-else-if="!profile || !hasProfileData" class="empty-state">
      <el-empty description="暂无兴趣数据，多看几个视频后会逐步生成画像" />
    </div>

    <div v-else class="profile-content">
      <div class="stats-grid">
        <div v-for="item in stats" :key="item.label" class="stat-card">
          <div class="stat-value">{{ item.value }}</div>
          <div class="stat-label">{{ item.label }}{{ item.unit }}</div>
        </div>
      </div>

      <section class="section">
        <div class="section-head">
          <h3>分区偏好</h3>
          <span>Top {{ topCategories.length }} · 按行为权重排序</span>
        </div>
        <div class="category-bars">
          <div v-for="item in topCategories" :key="item.id" class="bar-item">
            <div class="bar-meta">
              <span class="bar-label">{{ item.name }}</span>
              <span class="bar-value">{{ item.weight }}</span>
            </div>
            <div class="bar-track">
              <div class="bar-fill" :style="{ width: `${item.weight / maxCategoryWeight * 100}%` }"></div>
            </div>
          </div>
        </div>
      </section>

      <section class="section tag-section">
        <div class="section-head">
          <h3>兴趣标签</h3>
          <span>按行为权重排序</span>
        </div>
        <div class="tag-cloud">
          <span
            v-for="item in topTags"
            :key="item.name"
            class="interest-tag"
            :style="{
              '--tag-ratio': item.weight / maxTagWeight,
              fontSize: `${12 + item.weight / maxTagWeight * 8}px`
            }"
          >
            {{ item.name }}
            <em>×{{ item.weight }}</em>
          </span>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.interests-panel {
  padding: 24px;
  background: #fff;
  border-radius: 6px;
}

.panel-head {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 22px;
}

.panel-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  color: #18191c;
}

.panel-subtitle {
  margin: 8px 0 0;
  font-size: 13px;
  color: #61666d;
}

.duration-card {
  min-width: 142px;
  padding: 12px 16px;
  border: 1px solid #e3e5e7;
  border-radius: 6px;
  background: #f6f7f8;
  display: grid;
  gap: 4px;
}

.duration-card strong {
  font-size: 16px;
  color: #18191c;
}

.duration-card span {
  font-size: 12px;
  color: #9499a0;
}

.duration-label {
  color: #61666d;
}

.loading-state,
.empty-state {
  padding: 44px 0;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 18px;
}

.stat-card {
  padding: 16px;
  border: 1px solid #e3e5e7;
  border-radius: 6px;
  background: #fff;
}

.stat-value {
  font-size: 24px;
  font-weight: 700;
  color: #18191c;
  line-height: 1.2;
}

.stat-label {
  margin-top: 6px;
  font-size: 12px;
  color: #61666d;
}

.section {
  padding: 18px;
  border: 1px solid #e3e5e7;
  border-radius: 6px;
  background: #fff;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.section-head h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: #18191c;
}

.section-head span {
  font-size: 12px;
  color: #9499a0;
  white-space: nowrap;
}

.category-bars {
  display: grid;
  gap: 12px;
}

.bar-meta {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 6px;
}

.bar-label {
  font-size: 13px;
  color: #18191c;
}

.bar-value {
  font-size: 12px;
  color: #9499a0;
}

.bar-track {
  height: 8px;
  background: #f1f2f3;
  border-radius: 999px;
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  background: linear-gradient(90deg, #00a1d6, #73c9e5);
  border-radius: inherit;
  transition: width 0.4s ease;
}

.tag-section {
  margin-top: 18px;
}

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.interest-tag {
  --tag-ratio: 0.5;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 220px;
  padding: 6px 11px;
  border: 1px solid rgba(0, 161, 214, calc(0.18 + var(--tag-ratio) * 0.32));
  border-radius: 999px;
  color: #0077a3;
  background: rgba(0, 161, 214, calc(0.06 + var(--tag-ratio) * 0.12));
  line-height: 1.2;
}

.interest-tag em {
  font-style: normal;
  font-size: 11px;
  color: #9499a0;
}
</style>
