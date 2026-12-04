import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { usePortalResource } from './usePortalResource'

describe('portal request ordering', () => {
  it('ignores a stale success after a newer filter request', async () => {
    let resource: ReturnType<typeof usePortalResource<string>>
    const w = mount({ setup() { resource = usePortalResource<string>(); return () => null } })
    let finish!: (value: any) => void
    const first = resource!.load(() => new Promise(resolve => { finish = resolve }))
    await resource!.load(async () => ({ code: 200, data: { list: ['new filter'], total: 1 } }))
    finish({ code: 200, data: { list: ['stale filter'], total: 1 } }); await first
    expect(resource!.list.value).toEqual(['new filter'])
    expect(resource!.loading.value).toBe(false)
    w.unmount()
  })
})
