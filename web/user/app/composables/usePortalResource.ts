import { onBeforeUnmount, ref } from 'vue'

// Only the latest request may publish state when users change filters quickly.
export function usePortalResource<T>() {
  const list = ref<T[]>([])
  const total = ref(0)
  const loading = ref(false)
  const error = ref('')
  let version = 0
  async function load(request: () => Promise<any>) {
    const current = ++version
    loading.value = true
    error.value = ''
    try {
      const response = await request()
      if (current !== version) return
      if (response?.code !== 200 || !Array.isArray(response?.data?.list)) throw new Error('invalid response')
      list.value = response.data.list
      total.value = Number(response.data.total) || 0
    } catch {
      if (current !== version) return
      list.value = []
      total.value = 0
      error.value = '加载失败，请稍后重试'
    } finally {
      if (current === version) loading.value = false
    }
  }
  onBeforeUnmount(() => { version++ })
  return { list, total, loading, error, load }
}
