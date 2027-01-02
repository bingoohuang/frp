<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">服务与日志</h1>
        <p class="page-subtitle">进程指标与最近 500 行脱敏日志</p>
      </div>
      <el-button size="small" @click="refreshLogs">刷新日志</el-button>
    </div>

    <div class="metric-grid">
      <div class="metric-card">
        <div class="metric-label">运行方式</div>
        <div class="metric-value">{{ info?.serviceMode === 'service' ? '系统服务' : '前台运行' }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">CPU</div>
        <div class="metric-value">{{ process.cpuPercent.toFixed(1) }}%</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">内存 (RSS)</div>
        <div class="metric-value">{{ formatBytes(process.memUsed) }}</div>
        <div class="metric-note">总计 {{ formatBytes(process.memTotal) }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">Goroutines</div>
        <div class="metric-value">{{ process.goroutines }}</div>
        <div class="metric-note">PID {{ process.pid }}</div>
      </div>
    </div>

    <el-card shadow="never" class="card-section">
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="按关键字过滤"
          clearable
          size="small"
          class="search-input"
          @input="refreshLogs"
        />
        <el-select v-model="tail" size="small" class="tail-select" @change="refreshLogs">
          <el-option :value="50" label="最近 50 行" />
          <el-option :value="200" label="最近 200 行" />
          <el-option :value="500" label="最近 500 行" />
        </el-select>
        <el-switch v-model="autoRefresh" size="small" active-text="自动刷新" />
        <el-button size="small" :disabled="!lines.length" @click="copyLogs">复制</el-button>
      </div>

      <div v-if="logsError" class="error-banner">{{ logsError }}</div>
      <pre class="log-viewer mono">{{ lines.length ? lines.join('\n') : '暂无日志' }}</pre>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElButton, ElCard, ElInput, ElMessage, ElOption, ElSelect, ElSwitch } from 'element-plus'
import { getLogs } from '../api/fost'
import { useDashboard } from '../composables/useDashboard'
import { usePolling } from '../composables/usePolling'
import { formatBytes } from '../utils/format'

const { info, status } = useDashboard()
const keyword = ref('')
const tail = ref(200)
const autoRefresh = ref(true)

const fetcher = () => getLogs(tail.value, keyword.value.trim())
const { data, error: logsError, refresh: refreshLogs, pause, resume } = usePolling(fetcher, 3000)

const lines = computed(() => data.value?.lines ?? [])
const process = computed(() => status.value?.process ?? {
  cpuPercent: 0,
  memUsed: 0,
  memTotal: 0,
  goroutines: 0,
  pid: 0,
})

watch(autoRefresh, (enabled) => {
  if (enabled) resume()
  else pause()
})

const copyLogs = async () => {
  try {
    await navigator.clipboard.writeText(lines.value.join('\n'))
    ElMessage.success('已复制日志')
  } catch {
    ElMessage.warning('复制失败，请检查浏览器权限')
  }
}
</script>

<style scoped lang="scss">
.toolbar {
  display: flex;
  align-items: center;
  gap: $spacing-md;
  margin-bottom: $spacing-md;
  flex-wrap: wrap;
}

.search-input {
  width: 200px;
}

.tail-select {
  width: 140px;
}

.log-viewer {
  margin: 0;
  padding: $spacing-md;
  max-height: 60vh;
  overflow: auto;
  border-radius: $radius-sm;
  background: $color-bg-tertiary;
  border: 1px solid $color-border-lighter;
  color: $color-text-primary;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
