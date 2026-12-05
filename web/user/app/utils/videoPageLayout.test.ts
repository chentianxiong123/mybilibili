import { describe, expect, it } from 'vitest'
import { videoPageSize } from './videoPageLayout'

describe('video page sizing', () => {
  it.each([[1440, 900, 978], [1280, 800, 818], [960, 720, 668], [390, 844, 668]])(
    'keeps measured gutters and minimum canvas at %ipx', (width, height, expected) => {
      const size = videoPageSize(width, height)
      expect(size.width).toBe(expected)
      expect(Math.abs(size.height - size.width * 9 / 16)).toBeLessThanOrEqual(0.5)
    },
  )
  it('limits the player by height on wide and ultrawide screens', () => {
    expect(videoPageSize(1920, 1080)).toEqual({ width: 1354, height: 762 })
    expect(videoPageSize(3840, 1080)).toEqual(videoPageSize(1920, 1080))
    expect(videoPageSize(3840, 2160).width).toBe(1694)
  })
  it.each([[1536, 864, 988, 556], [1280, 720, 732, 412], [2400, 1350, 1694, 953], [7680, 4320, 1694, 953]])(
    'fits the video after real browser zoom to %i × %i', (width, height, expectedWidth, expectedHeight) => {
      expect(videoPageSize(width, height)).toEqual({ width: expectedWidth, height: expectedHeight })
    },
  )
  it('uses viewport breakpoints while excluding the scrollbar from available width', () => {
    expect(videoPageSize(1681, 1080, 1666).width).toBe(1143)
    expect(videoPageSize(1680, 1080, 1665).width).toBe(1203)
    expect(videoPageSize(1690, 900).width).toBe(1052)
    expect(videoPageSize(1691, 900).width).toBe(1034)
  })
  it('keeps the minimum video canvas even when the window is very short', () => {
    expect(videoPageSize(1280, 200)).toEqual({ width: 668, height: 376 })
  })
})
