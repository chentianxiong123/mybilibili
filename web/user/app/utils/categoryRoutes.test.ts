import { describe, expect, it } from 'vitest'
import { canonicalCategoryPath, canonicalPopularRankingPath, categoryLandingIds, categorySlugIds } from './categoryRoutes'

describe('canonical category routes', () => {
  it('maps API category IDs to canonical public paths', () => {
    expect(canonicalCategoryPath(167)).toBe('/guochuang')
    expect(canonicalCategoryPath(11)).toBe('/tv')
    expect(canonicalCategoryPath(71)).toBe('/variety')
    expect(canonicalCategoryPath(177)).toBe('/documentary')
    expect(canonicalCategoryPath(1)).toBe('/c/douga')
    expect(canonicalCategoryPath(36)).toBe('/c/knowledge')
    expect(canonicalCategoryPath(13)).toBe('/anime/')
    expect(canonicalCategoryPath(23)).toBe('/movie/')
    expect(canonicalCategoryPath(181)).toBe('/c/cinephile/')
    expect(canonicalCategoryPath(0)).toBe('/v/popular/all')
  })

  it('keeps the API category mapping explicit', () => {
    expect(categoryLandingIds).toEqual({ guochuang: 167, tv: 11, variety: 71, documentary: 177 })
    expect(categorySlugIds).toMatchObject({ douga: 1, game: 4, music: 3, vlog: 160, home: 239 })
  })

  it('builds ranking paths only for valid tab identifiers', () => {
    expect(canonicalPopularRankingPath()).toBe('/v/popular/rank/all')
    expect(canonicalPopularRankingPath('weekly')).toBe('/v/popular/rank/weekly')
    expect(() => canonicalPopularRankingPath('../outside')).toThrow(TypeError)
  })
})
