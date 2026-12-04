<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import PortalStatus from '@/components/portal/PortalStatus.vue'
import PortalDetail from '@/components/portal/PortalDetail.vue'
import { portalApi, type PortalEntry } from '@/api/portal'
import { usePortalResource } from '@/composables/usePortalResource'
import { hasAuthSession } from '@/utils/auth'
import { useAppStore } from '@/stores/app'
import '@/assets/site/css/portal.css'

const store = useAppStore()
const route = useRoute()
const router = useRouter()
const mine = computed(() => route.hash === '#/mine')
const page = ref(1)
const selected = ref<PortalEntry | null>(null)
const joining = ref(false)
const actionError = ref('')
const { list, total, loading, error, load } = usePortalResource<PortalEntry>()
function refresh() { return load(() => portalApi.entries('activity', page.value, 20, mine.value)) }
function login() { store.openLogin = true }
async function selectTab(value: boolean) {
  if (value && !hasAuthSession()) { login(); return }
  page.value = 1
  await router.replace({ hash: value ? '#/mine' : '#/list' })
}
watch(() => route.hash, () => { page.value = 1; refresh() })
function activityState(e: PortalEntry) {
  const now = Date.now()
  if (e.endsAt && now >= Date.parse(e.endsAt)) return '已结束'
  if (e.startsAt && now < Date.parse(e.startsAt)) return '未开始'
  return '进行中'
}
function date(value: string | null) { return value ? new Date(value).toLocaleDateString('sv-SE') : '不限' }
async function participate() {
  if (!selected.value || joining.value) return
  if (!hasAuthSession()) { login(); return }
  joining.value = true
  actionError.value = ''
  try {
    const response = await portalApi.participate(selected.value.id, !selected.value.joined)
    if (response.code !== 200) throw new Error(response.message)
    selected.value.joined = response.data.joined
    await refresh()
  } catch (e: any) { actionError.value = e?.response?.data?.message || '操作失败，请重试' }
  finally { joining.value = false }
}
function open(entry: PortalEntry) { selected.value = entry; actionError.value = '' }
async function turn(delta: number) { page.value += delta; await refresh() }
onMounted(refresh)
useHead({ title: '活动列表 - mybilibili', htmlAttrs: { class: 'portal-document' } })
</script>

<template>
  <div class="activity-page portal-page">
    <div class="portal-header"><HeaderBar :is-fix-header-bar="true" :full-navigation="true" /></div>
    <main class="activity-main">
      <nav class="activity-tabs" aria-label="活动列表">
        <h1><span aria-hidden="true">⚑</span> 活动列表</h1>
        <button :aria-pressed="!mine" :class="{ active: !mine }" @click="selectTab(false)">全部</button>
        <button :aria-pressed="mine" :class="{ active: mine }" @click="selectTab(true)">我参与的</button>
      </nav>
      <PortalStatus :loading="loading" :error="error" :empty="!list.length" :message="mine ? '你还没有参与活动，去全部活动看看吧' : '暂无已发布活动，敬请期待'" @retry="refresh" />
      <div v-if="!loading && !error" class="activity-grid">
        <button v-for="entry in list" :key="entry.id" class="activity-card" @click="open(entry)">
          <img v-if="entry.coverUrl" :src="entry.coverUrl" :alt="entry.title"><span v-else class="activity-cover" aria-hidden="true">⚑</span>
          <div class="activity-info"><h2>{{ entry.title }}</h2><div class="tags"><span v-if="entry.category">{{ entry.category }}</span><span v-for="tag in entry.tags" :key="tag">{{ tag }}</span><span v-if="entry.joined" class="joined">已参与</span></div><p>{{ date(entry.startsAt) }} 至 {{ date(entry.endsAt) }} <span>{{ activityState(entry) }}</span></p></div>
        </button>
      </div>
      <nav v-if="total > 20" class="pagination" aria-label="活动分页"><button :disabled="page === 1 || loading" @click="turn(-1)">上一页</button><span>{{ page }} / {{ Math.ceil(total / 20) }}</span><button :disabled="page * 20 >= total || loading" @click="turn(1)">下一页</button></nav>
    </main>
    <PortalDetail :entry="selected" @close="selected = null">
      <p v-if="selected" class="activity-period">{{ date(selected.startsAt) }} 至 {{ date(selected.endsAt) }} · {{ activityState(selected) }}</p>
      <p v-if="actionError" role="alert" class="action-error">{{ actionError }}</p>
      <button v-if="selected" class="participation" :disabled="joining || (!selected.joined && activityState(selected) !== '进行中')" @click="participate">{{ joining ? '处理中…' : selected.joined ? '取消参与' : '参与活动' }}</button>
    </PortalDetail>
  </div>
</template>

<style scoped>
.activity-page { min-height: 100vh; background: #fff; color: #18191c; }
.portal-header { height: 64px; }
.activity-main { width: min(1100px, calc(100% - 48px)); margin: 30px auto 80px; }
.activity-tabs { display: flex; align-items: center; height: 50px; gap: 40px; border-bottom: 1px solid #f1f2f3; }
h1 { font-size: 18px; font-weight: 500; } h1 span { display: inline-block; color: #ff8546; font-size: 28px; margin-right: 8px; transform: rotate(-15deg); }
.activity-tabs button { position: relative; height: 100%; color: #9499a0; font-size: 16px; border: 0; background: transparent; cursor: pointer; }
.activity-tabs .active { color: #fb7299; font-weight: 500; }
.active::after { content: ''; position: absolute; bottom: 9px; left: 25%; width: 50%; height: 3px; background: #fb7299; border-radius: 3px; }
.activity-grid { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 24px 60px; padding: 24px 16px; }
.activity-card { display: flex; gap: 12px; text-align: left; border: 0; padding: 0; background: transparent; cursor: pointer; min-width: 0; color: inherit; }
.activity-card img,.activity-cover { flex: 0 0 90px; width: 90px; height: 90px; border-radius: 8px; object-fit: cover; }
.activity-cover { display: grid; place-items: center; background: #fff0f5; color: #fb7299; font-size: 40px; }
.activity-info { flex: 1; min-width: 0; display: flex; flex-direction: column; }
h2 { font-size: 16px; line-height: 23px; margin: 0 0 6px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.activity-card:hover h2 { color: #00aeec; }
.tags { display: flex; flex-wrap: wrap; gap: 5px; }
.tags span { font-size: 10px; color: #9499a0; background: #f1f2f3; padding: 2px 5px; border-radius: 2px; }
.tags .joined { color: #fb7299; background: #fff0f5; }
.activity-info p { color: #9499a0; font-size: 12px; margin-top: auto; padding-top: 8px; }
.activity-info p span { margin-left: 8px; }
.pagination { display: flex; align-items: center; justify-content: center; gap: 20px; margin-top: 24px; }
.pagination button { padding: 7px 14px; background: white; border: 1px solid #e3e5e7; border-radius: 4px; cursor: pointer; }
.activity-period { color: #9499a0; margin-bottom: 16px; }
.participation { background: #fb7299; color: white; border: 0; border-radius: 6px; padding: 10px 28px; cursor: pointer; }
button:disabled { opacity: .5; cursor: default; }
.action-error { color: #f25d8e; margin-bottom: 10px; }
@media(max-width: 760px) { .activity-grid { grid-template-columns: 1fr; padding-inline: 0; } .activity-tabs { gap: 24px; } }
</style>
