<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ChannelMasthead from '@/components/channels/ChannelMasthead.vue'
import ChannelFooter from '@/components/channels/ChannelFooter.vue'
import { animeIndexYears, useAnimeChannel } from '@/composables/useAnimeChannel'
import { ANIME_SORTS, ANIME_STYLES, filterAnimeCatalog, readAnimeCatalogQuery } from '@/utils/animeCatalog'

const route = useRoute()
const router = useRouter()
const { videos, loading, error, load } = useAnimeChannel()
const state = computed(() => readAnimeCatalogQuery(route.query, route.hash))
const ascending = computed(() => String(route.query.asc || '') === '1')
const filtered = computed(() => filterAnimeCatalog(videos.value, state.value.filters, state.value.order, ascending.value))
const pageCount = computed(() => Math.max(1, Math.ceil(filtered.value.length / 20)))
const pageNumber = computed(() => Math.min(state.value.page, pageCount.value))
const visible = computed(() => filtered.value.slice((pageNumber.value - 1) * 20, pageNumber.value * 20))
const activeFilters = computed(() => Object.keys(state.value.filters).length)
const pagination = computed(() => {
  const pages = [...new Set([1, pageCount.value, ...Array.from({ length: 5 }, (_, index) => pageNumber.value - 2 + index)])].filter(page => page >= 1 && page <= pageCount.value).sort((a, b) => a - b)
  return pages.flatMap((page, index) => index && page - pages[index - 1] > 1 ? [`gap-${page}`, page] : [page])
})
const filters = [
  { key: 'type', name: '类型', values: ['正片', '电影', '其他'] },
  { key: 'language', name: '配音', values: ['原声', '中文配音'] },
  { key: 'area', name: '地区', values: ['日本', '美国', '其他'] },
  { key: 'status', name: '状态', values: ['完结', '连载'] },
  { key: 'copyright', name: '版权', values: ['独家', '其他'] },
  { key: 'payment', name: '付费', values: ['免费', '付费', '大会员'] },
  { key: 'month', name: '季度', values: ['1月', '4月', '7月', '10月'] },
  { key: 'year', name: '年份', values: [...animeIndexYears(), ...Array.from({ length: 5 }, (_, i) => new Date().getFullYear() - 7 - i)].map(String).concat(['2014-2010', '2009-2005', '2004-2000', '90年代', '80年代', '更早']) },
  { key: 'style', name: '风格', values: ANIME_STYLES },
]
function updateQuery(extra: Record<string, string | number | undefined>) {
  const query: Record<string, string | number> = { ...state.value.filters, order: state.value.order, ...(ascending.value ? { asc: '1' } : {}), page: 1 }
  for (const [key, value] of Object.entries(extra)) {
    if (value === undefined || value === '' || value === 'all') delete query[key]
    else query[key] = value
  }
  router.replace({ path: '/anime/index', query, hash: '' })
}
function chooseSort(order: string) {
  updateQuery({ order, asc: order === state.value.order && !ascending.value ? '1' : undefined })
}
function clearFilters() { router.replace({ path: '/anime/index', query: { order: state.value.order }, hash: '' }) }
onMounted(load)
</script>

<template>
  <div class="anime-catalog-page">
    <ChannelMasthead />
    <main class="anime-catalog">
      <nav class="catalog-crumb" aria-label="番剧栏目">
        <a href="/anime">全部</a><a href="/anime/timeline">新番时间表</a><a href="/anime/index" aria-current="page">番剧索引</a>
      </nav>
      <div class="catalog-body">
        <section class="catalog-results" aria-label="番剧列表" :aria-busy="loading">
          <div class="catalog-sort" aria-label="排序">
            <button v-for="sort in ANIME_SORTS" :key="sort.value" :class="{ selected: state.order === sort.value }" :aria-pressed="state.order === sort.value" @click="chooseSort(sort.value)">{{ sort.label }}<span class="sort-arrow" :class="{ ascending: state.order === sort.value && ascending }" aria-hidden="true"><i class="up" /><i class="down" /></span></button>
          </div>
          <div v-if="loading" class="catalog-grid" aria-label="正在加载番剧">
            <div v-for="n in 20" :key="n" class="catalog-item skeleton-item"><div class="catalog-cover skeleton" /><div class="skeleton skeleton-line" /></div>
          </div>
          <div v-else-if="error" class="catalog-state" role="alert"><i class="iconfont icon-dianshi" aria-hidden="true" /><p>{{ error }}</p><button @click="load">重新加载</button></div>
          <div v-else-if="!visible.length" class="catalog-state" role="status"><i class="iconfont icon-dianshi" aria-hidden="true" /><p>{{ activeFilters ? '暂无符合筛选条件的番剧' : '还没有番剧内容' }}</p><span>番剧内容与筛选信息由本站提供</span><button v-if="activeFilters" @click="clearFilters">清除筛选</button><a v-else href="/anime">返回番剧首页</a></div>
          <div v-else class="catalog-grid">
            <article v-for="video in visible" :key="video.manuscriptId" class="catalog-item">
              <a :href="video.href" class="catalog-cover" :aria-label="video.title"><img v-if="video.coverUrl" :src="video.coverUrl" :alt="video.title" loading="lazy"><i v-else class="iconfont icon-dianshi" aria-hidden="true" /></a>
              <a :href="video.href" class="catalog-item-title" :title="video.title">{{ video.title }}</a>
              <p class="catalog-item-info" :title="video.subtitle">{{ video.subtitle }}</p>
            </article>
          </div>
          <nav v-if="filtered.length > 20" class="catalog-pagination" aria-label="列表分页"><button :disabled="pageNumber <= 1" @click="updateQuery({ page: pageNumber - 1 })">上一页</button><template v-for="page in pagination" :key="page"><span v-if="typeof page === 'string'" aria-hidden="true">…</span><button v-else :aria-current="page === pageNumber ? 'page' : undefined" @click="updateQuery({ page })">{{ page }}</button></template><button :disabled="pageNumber >= pageCount" @click="updateQuery({ page: pageNumber + 1 })">下一页</button><span>共 {{ pageCount }} 页 / {{ filtered.length }} 个</span></nav>
        </section>
        <aside class="catalog-filter" aria-label="筛选番剧">
          <h1>筛选</h1>
          <div v-for="filter in filters" :key="filter.key" class="filter-block">
            <span class="filter-name">{{ filter.name }}</span>
            <div class="filter-values" :class="{ 'free-width': filter.key === 'year' || filter.key === 'payment' }"><button :class="{ selected: !state.filters[filter.key] }" :aria-pressed="!state.filters[filter.key]" @click="updateQuery({ [filter.key]: undefined })">全部</button><button v-for="value in filter.values" :key="value" :class="{ selected: state.filters[filter.key] === value }" :aria-pressed="state.filters[filter.key] === value" @click="updateQuery({ [filter.key]: value })">{{ value }}</button></div>
          </div>
        </aside>
      </div>
    </main>
    <ChannelFooter />
  </div>
</template>

<style scoped>
.anime-catalog-page { min-width: 1100px; max-width: 2560px; min-height: 100vh; margin: 0 auto; background: #fff; font-family: 'Microsoft Yahei', Tahoma, Helvetica, Arial, '宋体', sans-serif; font-size: 16px; line-height: normal; color: #18191c; }
.anime-catalog-page a { text-decoration: none; color: inherit; }
.anime-catalog-page button { font-family: inherit; cursor: pointer; }
.anime-catalog { width: 1160px; margin: 0 auto 20px; }
.catalog-crumb { display: flex; align-items: center; height: 28px; padding-top: 9px; padding-bottom: 20px; box-sizing: content-box; }
.catalog-crumb a { padding-right: 20px; font-size: 14px; line-height: 28px; color: #61666d; }
.catalog-crumb a[aria-current='page'], .catalog-crumb a:hover { color: #00aeec; }
.catalog-body { display: grid; grid-template-columns: 900px 260px; }
.catalog-results, .catalog-filter { padding-top: 20px; min-width: 0; }
.catalog-sort { display: flex; align-items: flex-start; height: 44px; }
.catalog-sort button { width: 80px; margin-right: 20px; padding: 0; border: 0; background: none; text-align: left; font-size: 14px; line-height: 14px; color: #18191c; white-space: nowrap; }
.catalog-sort .selected, .filter-values .selected { color: #00aeec; }
.catalog-sort button { position: relative; height: 14px; }
.sort-arrow { position: absolute; left: 60px; top: 0; height: 14px; width: 10px; }
.sort-arrow i { position: absolute; left: 2px; width: 0; height: 0; border-left: 5px dashed transparent; border-right: 5px dashed transparent; }
.sort-arrow .up { top: 0; border-bottom: 5px solid #ddd; }
.sort-arrow .down { bottom: 0; border-top: 5px solid #ddd; }
.selected .sort-arrow:not(.ascending) .down { border-top-color: currentColor; }
.selected .sort-arrow.ascending .up { border-bottom-color: currentColor; }
.catalog-grid { display: grid; grid-template-columns: repeat(5, 160px); column-gap: 20px; }
.catalog-item { width: 160px; height: 304px; }
.catalog-cover { position: relative; display: flex; align-items: center; justify-content: center; width: 160px; height: 214px; border-radius: 4px; overflow: hidden; background: #f1f2f3; }
.catalog-cover img { display: block; height: 100%; width: 100%; object-fit: cover; }
.catalog-cover i { color: #c9ccd0; font-size: 40px; }
.catalog-item-title { display: block; margin-top: 10px; font-size: 14px; line-height: 22px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.catalog-item-title:hover { color: #00aeec; }
.catalog-item-info { margin: 0; font-size: 12px; line-height: 18px; color: #99a2aa; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.catalog-filter h1 { height: 44px; margin: 0; padding: 0; font-size: 18px; line-height: 18px; font-weight: 400; }
.filter-block { display: flex; margin-bottom: 16px; }
.filter-name { flex: 0 0 52px; min-height: 30px; color: #9499a0; font-size: 12px; line-height: 12px; }
.filter-values { display: flex; flex-wrap: wrap; flex: 1; min-width: 0; }
.filter-values button { display: flex; align-items: flex-start; flex: 0 0 25%; box-sizing: border-box; min-width: 0; height: 30px; padding: 0 2px 0 0; border: 0; background: transparent; text-align: left; color: #18191c; font-size: 12px; line-height: 12px; white-space: nowrap; }
.filter-values.free-width button { flex: 0 0 auto; padding-right: 20px; }
.filter-values button:hover { color: #00aeec; }
.catalog-state { box-sizing: border-box; display: flex; align-items: center; flex-direction: column; justify-content: center; min-height: 608px; padding: 40px; gap: 16px; color: #9499a0; font-size: 14px; }
.catalog-state > i { font-size: 60px; color: #c9ccd0; }
.catalog-state p { margin: 0; color: #61666d; }
.catalog-state button, .catalog-state a { padding: 8px 20px; border: 1px solid #00aeec; border-radius: 4px; background: #fff; color: #00aeec; }
.skeleton { background: #f1f2f3; }
.skeleton-line { height: 18px; margin-top: 10px; width: 85%; border-radius: 4px; }
.catalog-pagination { display: flex; justify-content: center; align-items: center; flex-wrap: wrap; gap: 6px; padding: 20px 0; font-size: 12px; }
.catalog-pagination button { height: 32px; min-width: 32px; padding: 0 10px; border: 1px solid #ddd; border-radius: 4px; background: #fff; color: #18191c; }
.catalog-pagination [aria-current='page'] { background: #00aeec; border-color: #00aeec; color: #fff; }
.catalog-pagination button:disabled { opacity: .4; cursor: default; }
.catalog-pagination span { margin-left: 10px; }
@media (max-width: 1399.9px) { .anime-catalog { width: 980px; } .catalog-body { grid-template-columns: 720px 260px; } .catalog-grid { grid-template-columns: repeat(4, 160px); } }
</style>
