import { describe, expect, it } from 'vitest'
import { videoPageSize } from './videoPageLayout'

describe('video page sizing', () => {
  it.each([[1440, 900, 978], [1280, 800, 818], [960, 720, 668], [390, 844, 668]])(
    'keeps measured gutters and minimum canvas at %ipx', (width, height, expected) => {
      const size = videoPageSize(width, height)
      expect(size.width).toBe(expected)
      expect(size.width / size.height).toBeCloseTo(16 / 9)
    },
  )
  it('limits the player by height on wide and ultrawide screens', () => {
    expect(videoPageSize(1920, 1080).width).toBeCloseTo(1354.67, 1)
    expect(videoPageSize(3840, 1080)).toEqual(videoPageSize(1920, 1080))
    expect(videoPageSize(3840, 2160).width).toBe(1694)
  })
  it('keeps the aspect ratio even when the window is very short', () => {
    expect(videoPageSize(1280, 200)).toEqual({ width: 668, height: 375.75 })
  })
})
