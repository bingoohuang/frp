import { computed, ref, shallowRef } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { getInfo, getStatus, type FostInfo, type FostStatus } from '../api/fost'

const info = shallowRef<FostInfo | null>(null)
const status = shallowRef<FostStatus | null>(null)
const infoError = ref('')
const statusError = ref('')
const lastUpdated = ref<Date | null>(null)
let started = false

const refreshInfo = async () => {
  try {
    info.value = await getInfo()
    infoError.value = ''
  } catch (err: any) {
    infoError.value = err?.message || 'Unknown error'
  }
}

const refreshStatus = async () => {
  try {
    status.value = await getStatus()
    statusError.value = ''
    lastUpdated.value = new Date()
  } catch (err: any) {
    statusError.value = err?.message || 'Unknown error'
  }
}

const connected = computed(() => status.value?.connected ?? false)

export function useDashboard() {
  if (!started) {
    started = true
    void refreshInfo()
    void refreshStatus()
    useIntervalFn(refreshStatus, 3000)
  }
  return {
    info,
    status,
    infoError,
    statusError,
    lastUpdated,
    connected,
    refreshInfo,
    refreshStatus,
  }
}
