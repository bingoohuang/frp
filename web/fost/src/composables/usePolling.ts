import { onScopeDispose, ref, shallowRef } from 'vue'
import { useIntervalFn } from '@vueuse/core'

export function usePolling<T>(fetcher: () => Promise<T>, intervalMs = 3000) {
  const data = shallowRef<T | null>(null)
  const error = ref('')
  const loading = ref(false)
  const lastUpdated = ref<Date | null>(null)

  const refresh = async () => {
    loading.value = true
    try {
      data.value = await fetcher()
      error.value = ''
      lastUpdated.value = new Date()
    } catch (err: any) {
      error.value = err?.message || 'Unknown error'
    } finally {
      loading.value = false
    }
  }

  const { pause, resume } = useIntervalFn(refresh, intervalMs, {
    immediate: true,
  })
  onScopeDispose(pause)

  return { data, error, loading, lastUpdated, refresh, pause, resume }
}
