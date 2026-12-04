import { describe, expect, it } from 'vitest'
import { filterAnimeCatalog, readAnimeCatalogQuery } from './animeCatalog'

const video = (title: string, manuscript = {}, viewCount = 0, publishedAt = 0) => ({ title, manuscript, viewCount, publishedAt })

describe('番剧索引数据与地址状态', () => {
  it('兼容真站式 hash 与本站 query，识别首播年和风格编号', () => {
    expect(readAnimeCatalogQuery({}, '#order=4&style_id=10016&year=[2026,2027)&page=2')).toEqual({ order: 'score', filters: { style: '热血', year: '2026' }, page: 2 })
    expect(readAnimeCatalogQuery({ order: 'views', style: '日常', page: '-3' }, '#order=4&style_id=10016')).toEqual({ order: 'views', filters: { style: '日常' }, page: 1 })
  })
  it('忽略全部选项与不支持的排序，约束无效页码', () => {
    expect(readAnimeCatalogQuery({ year: '-1', style: 'all', order: 'unknown', page: 'abc' })).toEqual({ order: 'followers', filters: {}, page: 1 })
    expect(readAnimeCatalogQuery({ page: '2.9' }).page).toBe(2)
    expect(readAnimeCatalogQuery({ page: 'Infinity' }).page).toBe(1)
  })
  it('没有首播资料时不将上传年份冒充首播年份', () => {
    const list = [video('仅有上传日期', { uploadTime: '2026-01-01' }, 1, Date.parse('2026-01-01')), video('有番剧首播日期', { season: { premiereDate: '2026-04-01' } })]
    expect(filterAnimeCatalog(list, { year: '2026' }).map(item => item.title)).toEqual(['有番剧首播日期'])
  })
  it('组合风格与年份区间过滤，支持结构化标签', () => {
    const list = [video('匹配', { anime: { tags: [{ name: '热血' }], year: 2012 } }), video('年份不符', { styles: ['热血'], releaseYear: 2026 }), video('风格不符', { tags: '日常,治愈', year: 2012 })]
    expect(filterAnimeCatalog(list, { style: '热血', year: '2010-2014' }).map(item => item.title)).toEqual(['匹配'])
  })
  it('支持真站年份标签与早期年代过滤', () => {
    const list = [video('2012', { year: 2012 }), video('1995', { year: 1995 }), video('1985', { year: 1985 }), video('1975', { year: 1975 })]
    expect(filterAnimeCatalog(list, { year: '2014-2010' }).map(item => item.title)).toEqual(['2012'])
    expect(filterAnimeCatalog(list, { year: '90年代' }).map(item => item.title)).toEqual(['1995'])
    expect(filterAnimeCatalog(list, { year: '80年代' }).map(item => item.title)).toEqual(['1985'])
    expect(filterAnimeCatalog(list, { year: '更早' }).map(item => item.title)).toEqual(['1975'])
  })
  it('缺失版权等业务信息时不伪造匹配结果', () => {
    expect(filterAnimeCatalog([video('未知版权')], { copyright: '独家' })).toEqual([])
  })
  it('按本站播放量排序并保留输入顺序，支持反向排序', () => {
    const list = [video('a', {}, 3), video('b', {}, 10), video('c', {}, 1)]
    expect(filterAnimeCatalog(list, {}, 'views').map(item => item.title)).toEqual(['b', 'a', 'c'])
    expect(filterAnimeCatalog(list, {}, 'views', true).map(item => item.title)).toEqual(['c', 'a', 'b'])
    expect(list.map(item => item.title)).toEqual(['a', 'b', 'c'])
  })
  it('按真实评分和追番字段排序，缺失值不生成虚构数据', () => {
    const list = [video('未评分'), video('已评分', { season: { rating: { score: 8.5 }, followCount: 20 } })]
    expect(filterAnimeCatalog(list, {}, 'score')[0].title).toBe('已评分')
    expect(filterAnimeCatalog(list, {}, 'followers')[0].title).toBe('已评分')
    expect(list[0].manuscript).toEqual({})
  })
})
