import { describe, expect, it } from 'vitest'
import { downloadAvailability, downloadPlatforms, getDownloadPlatform } from './downloadCenter'

describe('download center platform data', () => {
  it('keeps the original eight platform choices and readable descriptions', () => {
    expect(downloadPlatforms.map(platform => platform.id)).toEqual([
      'android', 'ios', 'windows', 'macos', 'android-hd', 'ipad', 'car', 'tv',
    ])
    expect(downloadPlatforms.every(platform => platform.label && platform.description)).toBe(true)
    expect(getDownloadPlatform('tv').label).toBe('TV版')
  })

  it('does not advertise or fabricate a package before a local build is published', () => {
    expect(downloadAvailability).toEqual({
      published: false,
      packageUrl: null,
      statusText: '安装包暂未发布',
    })
    expect(getDownloadPlatform('unknown').id).toBe('android')
  })
})
