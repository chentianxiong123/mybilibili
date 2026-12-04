import type { AnimeVideo } from '@/composables/useAnimeChannel'

const ZONE = 'Asia/Shanghai'
const dateParts = new Intl.DateTimeFormat('en-CA', { timeZone: ZONE, year: 'numeric', month: '2-digit', day: '2-digit' })
const clock = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
export function timelineDateKey(value: Date | number | string): string {
  const date = value instanceof Date ? value : new Date(value)
  if (!Number.isFinite(date.getTime())) return ''
  const parts = Object.fromEntries(dateParts.formatToParts(date).map(part => [part.type, part.value]))
  return `${parts.year}-${parts.month}-${parts.day}`
}
export function animeTimelineDays(now = new Date()) {
  const today = timelineDateKey(now)
  const base = new Date(`${today}T12:00:00+08:00`).getTime()
  return Array.from({ length: 13 }, (_, index) => {
    const date = new Date(base + (index - 6) * 86400000)
    const key = timelineDateKey(date)
    return { key, date: `${Number(key.slice(5, 7))}-${Number(key.slice(8))}`, week: `周${'日一二三四五六'[new Date(`${key}T12:00:00+08:00`).getUTCDay()]}`, today: key === today }
  })
}
export interface AnimeTimelineEntry { video: AnimeVideo; date: string; time: string; label: string; timestamp: number }
/** Only explicit season schedule metadata is a broadcast time; uploads are not. */
export function animeTimelineEntries(videos: AnimeVideo[]): AnimeTimelineEntry[] {
  return videos.flatMap(video => {
    const source = video.manuscript.season || video.manuscript.anime || video.manuscript
    const schedule = Array.isArray(source.schedule) ? source.schedule : source.nextUpdateAt ? [{ publishAt: source.nextUpdateAt, title: source.updateLabel }] : []
    return schedule.flatMap(item => {
      const raw = item?.publishAt ?? item?.publishTime ?? item?.releaseAt
      if (raw == null || raw === '') return []
      // Unqualified backend dates are in the site's Shanghai time zone.
      const value = typeof raw === 'string' && /^\d{4}-\d\d-\d\d[ T]\d\d:\d\d(?::\d\d)?$/.test(raw) ? `${raw.replace(' ', 'T')}+08:00` : raw
      const date = new Date(typeof value === 'number' && value < 1e12 ? value * 1000 : value)
      if (!Number.isFinite(date.getTime())) return []
      return [{ video, date: timelineDateKey(date), time: clock.format(date), label: String(item.title || item.label || (item.episode ? `第${item.episode}话` : '更新')), timestamp: date.getTime() }]
    })
  }).sort((a, b) => a.timestamp - b.timestamp)
}
