<script setup>
import { ref, onMounted } from 'vue'
import { getTrackingStats } from '@/api/tracking'

const loading = ref(false)
const days = ref(7)
const rows = ref([])
const total = ref(0)

const eventLabel = { page_view: '页面浏览(PV)', click: '点击', impression: '曝光' }

async function loadData() {
  loading.value = true
  try {
    const res = await getTrackingStats(days.value)
    if (res.code === 200 && Array.isArray(res.data?.rows)) {
      rows.value = res.data.rows
      total.value = res.data.rows.reduce((sum, r) => sum + (r.count || 0), 0)
    }
  } catch (e) {
    console.error('加载埋点统计失败', e)
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <div class="tracking-stats">
    <h2 class="page-title">埋点事件统计</h2>
    <div class="toolbar">
      <el-select v-model="days" @change="loadData" style="width: 140px">
        <el-option :value="7" label="近 7 天" />
        <el-option :value="14" label="近 14 天" />
        <el-option :value="30" label="近 30 天" />
      </el-select>
      <el-button :loading="loading" @click="loadData">刷新</el-button>
      <span class="total">合计 {{ total.toLocaleString() }} 条</span>
    </div>
    <el-table :data="rows" v-loading="loading" border style="width: 100%">
      <el-table-column prop="event" label="事件类型" min-width="140">
        <template #default="{ row }">{{ eventLabel[row.event] || row.event }}</template>
      </el-table-column>
      <el-table-column prop="page" label="页面" min-width="240" />
      <el-table-column prop="count" label="事件数" width="140" sortable />
    </el-table>
    <el-empty v-if="!loading && rows.length === 0" description="暂无埋点数据（上报后即可在此查看）" />
  </div>
</template>

<style scoped>
.tracking-stats { padding: 20px; }
.page-title { margin: 0 0 16px; font-size: 20px; }
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.total { color: #606266; }
</style>
