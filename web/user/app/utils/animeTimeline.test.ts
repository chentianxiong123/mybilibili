import { describe, expect, it } from 'vitest'
import { animeTimelineDays, animeTimelineEntries, timelineDateKey } from './animeTimeline'
import type { AnimeVideo } from '@/composables/useAnimeChannel'
const video = (manuscript: any): AnimeVideo => ({ id: 1, manuscriptId: 1, href: '/video/BVLOCAL', title: '本站番剧', coverUrl: '', subtitle: '', description: '', viewCount: 0, publishedAt: 1, manuscript })

describe('番剧时间表', () => {
  it('固定使用上海时区，日期跨年及星期准确', () => {
    expect(timelineDateKey('2026-12-31T16:30:00Z')).toBe('2027-01-01')
    const days = animeTimelineDays(new Date('2026-12-03T00:00:00+08:00'))
    expect(days).toHaveLength(13)
    expect(days[0]).toMatchObject({ key: '2026-11-27', week: '周五' })
    expect(days[6]).toMatchObject({ key: '2026-12-03', week: '周四', today: true })
    expect(days.filter(day => day.today)).toHaveLength(1)
  })
  it('不将视频上传日期伪装成番剧排期', () => {
    expect(animeTimelineEntries([video({ uploadTime: '2026-12-03 17:00:00' })])).toEqual([])
  })
  it('规范显式排期，排序并忽略无效日期', () => {
    const entries = animeTimelineEntries([video({ season: { schedule: [
      { publishAt: '2026-12-04 17:00:00', episode: 2 },
      { publishAt: 'invalid' },
      { publishAt: '2026-12-03T09:00:00Z', title: '第1话' },
    ] } })])
    expect(entries.map(entry => [entry.date, entry.time, entry.label])).toEqual([
      ['2026-12-03', '17:00', '第1话'], ['2026-12-04', '17:00', '第2话'],
    ])
    expect(entries[0].video.href).toBe('/video/BVLOCAL')
  })
  it('兼容后端秒时间戳与单个下一次更新时间', () => {
    const entries = animeTimelineEntries([video({ anime: { nextUpdateAt: Date.parse('2026-12-03T17:00:00+08:00') / 1000, updateLabel: '更新至第3话' } })])
    expect(entries[0]).toMatchObject({ date: '2026-12-03', time: '17:00', label: '更新至第3话' })
  })
})
