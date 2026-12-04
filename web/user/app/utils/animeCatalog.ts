export const ANIME_STYLES = ['原创', '漫画改', '小说改', '游戏改', '特摄', '布袋戏', '热血', '穿越', '奇幻', '战斗', '搞笑', '日常', '科幻', '萌系', '治愈', '校园', '少儿', '泡面', '恋爱', '少女', '魔法', '冒险', '历史', '架空', '机战', '神魔', '声控', '运动', '励志', '音乐', '推理', '社团', '智斗', '催泪', '美食', '偶像', '乙女', '职场']
export const ANIME_STYLE_IDS = Object.fromEntries(['10010', '10011', '10012', '10013', '10102', '10015', '10016', '10017', '10018', '10020'].map((id, index) => [id, ANIME_STYLES[index]]))
export type AnimeCatalogFilters = Record<string, string>
export const ANIME_SORTS = [
  { value: 'followers', label: '追番人数' }, { value: 'updated', label: '更新时间' },
  { value: 'score', label: '最高评分' }, { value: 'views', label: '播放数量' },
  { value: 'premiere', label: '开播时间' },
]
const legacyOrders = { '3': 'followers', '0': 'updated', '4': 'score', '2': 'views', '5': 'premiere' }
export function readAnimeCatalogQuery(query: Record<string, unknown>, hash = '') {
  const fragment = new URLSearchParams(hash.replace(/^#/, ''))
  const read = (key: string) => String(query[key] ?? fragment.get(key) ?? '')
  const inputOrder = read('order')
  const order = legacyOrders[inputOrder] || (ANIME_SORTS.some(item => item.value === inputOrder) ? inputOrder : 'followers')
  const filters: AnimeCatalogFilters = {}
  for (const key of ['type', 'language', 'area', 'status', 'copyright', 'payment', 'month', 'year', 'style']) {
    const value = read(key)
    if (value && value !== '-1' && value !== 'all') filters[key] = value
  }
  const styleId = read('style_id')
  if (!filters.style && ANIME_STYLE_IDS[styleId]) filters.style = ANIME_STYLE_IDS[styleId]
  if (filters.year?.startsWith('[')) filters.year = filters.year.slice(1).split(',')[0]
  const requestedPage = Number(read('page'))
  return { order, filters, page: Number.isFinite(requestedPage) ? Math.max(1, Math.floor(requestedPage) || 1) : 1 }
}

function metadata(video: any) {
  const raw = video.manuscript || {}
  return raw.season || raw.anime || raw
}
function firstValue(...values: unknown[]) { return values.find(value => value !== undefined && value !== null && value !== '') }
function timestamp(value: unknown) {
  const number = typeof value === 'number' ? value : Date.parse(String(value ?? ''))
  return Number.isFinite(number) ? Number(number) : 0
}
export function filterAnimeCatalog<T extends { title: string; viewCount?: number; publishedAt?: unknown; manuscript?: any }>(videos: T[], filters: AnimeCatalogFilters, order = 'followers', ascending = false): T[] {
  const list = videos.filter(video => {
    const m = metadata(video)
    return Object.entries(filters).every(([key, value]) => {
      if (!value || value === 'all' || value === '-1') return true
      if (key === 'style') {
        const tags = firstValue(m.styles, m.tags, m.style, m.styleName)
        const names = Array.isArray(tags) ? tags.map(tag => typeof tag === 'object' && tag ? tag.name : tag) : String(tags ?? '').split(/[,，、\s]+/)
        return names.includes(value)
      }
      if (key === 'year') {
        // Upload dates are not premiere dates. Missing season metadata stays unknown.
        const year = firstValue(m.releaseYear, m.premiereYear, m.year, m.premiereDate ? new Date(m.premiereDate).getFullYear() : undefined)
        if (!year) return false
        const n = Number(year)
        if (value.includes('-')) { const bounds = value.split('-').map(Number); return n >= Math.min(...bounds) && n <= Math.max(...bounds) }
        if (value === '90年代') return n >= 1990 && n <= 1999
        if (value === '80年代') return n >= 1980 && n <= 1989
        if (value === '更早') return n < 1980
        return String(year) === value
      }
      const aliases = { type: ['seasonType', 'type'], language: ['language', 'spokenLanguage'], area: ['area', 'region'], status: ['seasonStatus', 'finishStatus'], copyright: ['copyright'], payment: ['payment', 'accessType'], month: ['premiereMonth', 'seasonMonth'] }
      const field = firstValue(...(aliases[key] || [key]).map(name => m[name]))
      return field !== undefined && String(field) === value
    })
  })
  const score = (video: T) => {
    const m = metadata(video)
    if (order === 'views') return Number(video.viewCount || 0)
    if (order === 'updated') return timestamp(firstValue(m.updatedAt, m.updateTime, video.publishedAt))
    if (order === 'premiere') return timestamp(firstValue(m.premiereDate, m.releaseDate))
    if (order === 'score') return Number(firstValue(m.score, m.rating?.score) || 0)
    return Number(firstValue(m.followers, m.followCount, m.favorites) || 0)
  }
  return list.sort((a, b) => (score(b) - score(a)) * (ascending ? -1 : 1))
}
