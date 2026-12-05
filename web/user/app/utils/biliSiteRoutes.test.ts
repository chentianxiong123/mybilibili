import { describe, expect, it } from 'vitest'
import {
  biliCanonicalRouteFamilies,
  biliFamilyForHostname,
  biliHostForFamily,
  biliSiteHref,
  isCanonicalBiliPath,
} from './biliSiteRoutes'

describe('strict service-host routing', () => {
  it('recognizes only configured service subdomains', () => {
    expect(biliFamilyForHostname('www.bili.localhost')).toBe('www')
    expect(biliFamilyForHostname('live.bili.localhost')).toBe('live')
    expect(biliFamilyForHostname('space.bili.localhost')).toBe('space')
    expect(biliFamilyForHostname('message.bili.localhost')).toBe('message')
    expect(biliFamilyForHostname('music.bili.localhost')).toBe('music')
    expect(biliFamilyForHostname('localhost')).toBe('www')
    expect(biliFamilyForHostname('localhost:3200')).toBe('www')
    expect(biliFamilyForHostname('download-audit.bili.localhost')).toBeNull()
    expect(biliFamilyForHostname('bili.localhost')).toBeNull()
    expect(biliFamilyForHostname('192.168.1.42')).toBeNull()
  })

  it('builds exact family hosts and canonical absolute URLs', () => {
    expect(biliSiteHref('space', '/42')).toBe('http://space.bili.localhost/42')
    expect(biliHostForFamily('space', 'MyBili.test')).toBe('space.mybili.test')
    expect(biliSiteHref('space', '/42/video?order=pubdate', 'mybili.test', 'https:', '8443'))
      .toBe('https://space.mybili.test:8443/42/video?order=pubdate')
    expect(() => biliSiteHref('space', '/space/42', 'mybili.test')).toThrow(TypeError)
    expect(() => biliSiteHref('www', '/history', 'mybili.test')).toThrow(TypeError)
    expect(() => biliSiteHref('member', '/platform/upload/video', 'mybili.test')).toThrow(TypeError)
    expect(biliSiteHref('message', '/whisper/42', 'mybili.test')).toBe('http://message.mybili.test/whisper/42')
  })

  it('accepts canonical paths only on their assigned service host', () => {
    expect(isCanonicalBiliPath('live', '/22102947')).toBe(true)
    expect(isCanonicalBiliPath('space', '/42/video')).toBe(true)
    expect(isCanonicalBiliPath('app', '/')).toBe(true)
    expect(isCanonicalBiliPath('game', '/platform')).toBe(true)
    expect(isCanonicalBiliPath('show', '/platform/home.html')).toBe(true)
    expect(isCanonicalBiliPath('account', '/account/info')).toBe(true)
    expect(isCanonicalBiliPath('account', '/big')).toBe(true)
    expect(isCanonicalBiliPath('www', '/big')).toBe(false)
    expect(isCanonicalBiliPath('member', '/platform/upload/video/frame')).toBe(true)
    expect(isCanonicalBiliPath('www', '/anime/index')).toBe(true)
    expect(isCanonicalBiliPath('message', '/whisper/42')).toBe(true)
    expect(isCanonicalBiliPath('message', '/reply')).toBe(true)
    expect(isCanonicalBiliPath('music', '/pc/music-center/')).toBe(true)
  })

  it('rejects old section prefixes and service paths on the wrong host', () => {
    for (const path of ['/live/22102947', '/space/42', '/download', '/game', '/mall', '/manga', '/profile/42', '/account-center/info', '/collection/42', '/category/11', '/popular', '/popular/rank/all', '/history', '/message', '/message/at', '/read', '/read/123', '/anime/catalog', '/v/anime', '/v/11', '/manuscript/12']) {
      expect(isCanonicalBiliPath('www', path), path).toBe(false)
    }
    expect(isCanonicalBiliPath('space', '/space/42')).toBe(false)
    expect(isCanonicalBiliPath('live', '/live/42')).toBe(false)
    expect(isCanonicalBiliPath('www', '/platform/upload')).toBe(false)
    expect(isCanonicalBiliPath('www', '/account/info')).toBe(false)
    expect(isCanonicalBiliPath('www', '/v/11')).toBe(false)
    expect(isCanonicalBiliPath('member', '/platform/upload/video')).toBe(false)
    expect(isCanonicalBiliPath('member', '/platform/upload-manager')).toBe(false)
    expect(isCanonicalBiliPath('member', '/platform/not-built')).toBe(false)
    expect(isCanonicalBiliPath('manga', '/classify')).toBe(false)
    expect(isCanonicalBiliPath('show', '/neul/index.html')).toBe(false)
    expect(isCanonicalBiliPath('message', '/message/reply')).toBe(false)
    expect(isCanonicalBiliPath('www', '/pc/music-center/')).toBe(false)
    expect(isCanonicalBiliPath('music', '/cheese/')).toBe(false)
  })

  it('keeps a public route inventory for audits', () => {
    expect(Object.keys(biliCanonicalRouteFamilies)).toEqual(['www', 'live', 'space', 'app', 'game', 'manga', 'music', 'show', 'account', 'member', 'message'])
  })
})
