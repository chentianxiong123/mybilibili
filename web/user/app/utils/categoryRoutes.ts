// Category IDs exposed by the local API mapped to canonical public-site paths.
export const categoryLandingIds = {
  guochuang: 167,
  tv: 11,
  variety: 71,
  documentary: 177,
} as const

export const categorySlugIds = {
  douga: 1,
  game: 4,
  kichiku: 119,
  music: 3,
  dance: 129,
  ent: 5,
  knowledge: 36,
  tech: 188,
  information: 202,
  food: 211,
  shortplay: 85,
  car: 223,
  fashion: 155,
  sports: 234,
  animal: 217,
  vlog: 160,
  painting: 162,
  ai: 188,
  home: 239,
  outdoors: 160,
} as const

export const categorySlugNames: Record<keyof typeof categorySlugIds, string> = {
  douga: '动画',
  game: '游戏',
  kichiku: '鬼畜',
  music: '音乐',
  dance: '舞蹈',
  ent: '娱乐',
  knowledge: '知识',
  tech: '科技',
  information: '资讯',
  food: '美食',
  shortplay: '短剧',
  car: '汽车',
  fashion: '时尚',
  sports: '运动',
  animal: '动物圈',
  vlog: 'VLOG',
  painting: '绘画',
  ai: 'AI',
  home: '家居房产',
  outdoors: '户外',
}

const namedCategoryPaths: Record<string, string> = {
  '11': '/tv',
  '13': '/anime/',
  '23': '/movie/',
  '71': '/variety',
  '167': '/guochuang',
  '177': '/documentary',
  '181': '/c/cinephile/',
}

export function canonicalCategoryPath(categoryId: string | number) {
  const id = String(categoryId)
  if (id === '0' || id === 'popular' || id === 'all') return '/v/popular/all'
  if (namedCategoryPaths[id]) return namedCategoryPaths[id]
  const slug = Object.entries(categorySlugIds).find(([, value]) => String(value) === id)?.[0]
  return slug ? '/c/' + slug : '/v/' + encodeURIComponent(id)
}

export function canonicalPopularRankingPath(tab = 'all') {
  if (!/^[a-z0-9-]+$/i.test(tab)) throw new TypeError('Invalid ranking tab')
  return '/v/popular/rank/' + tab
}
