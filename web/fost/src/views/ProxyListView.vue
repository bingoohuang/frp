<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">代理映射</h1>
        <p class="page-subtitle">查看各 TCP 映射的运行状态与远端监听地址</p>
      </div>
      <el-button size="small" @click="refreshStatus">刷新</el-button>
    </div>

    <div v-if="statusError" class="error-banner">{{ statusError }}</div>

    <div class="metric-grid">
      <div class="metric-card">
        <div class="metric-label">总数</div>
        <div class="metric-value">{{ summary.total }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">运行中</div>
        <div class="metric-value">{{ summary.running }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">等待 / 异常</div>
        <div class="metric-value">{{ summary.waiting }} / {{ summary.error }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">随机端口已分配</div>
        <div class="metric-value">{{ summary.randomResolved }} / {{ summary.randomTotal }}</div>
      </div>
    </div>

    <div class="toolbar">
      <el-input
        v-model="keyword"
        placeholder="搜索名称或地址"
        clearable
        size="small"
        class="search-input"
      />
      <el-select v-model="statusFilter" size="small" class="filter-select" placeholder="状态">
        <el-option label="全部" value="all" />
        <el-option label="运行中" value="running" />
        <el-option label="等待" value="waiting" />
        <el-option label="异常" value="error" />
      </el-select>
    </div>

    <el-table :data="filteredProxies" size="small" border style="width: 100%">
      <el-table-column prop="name" label="名称" min-width="160" show-overflow-tooltip />
      <el-table-column prop="type" label="类型" width="90" />
      <el-table-column label="状态" width="110">
        <template #default="{ row }">
          <span class="status-pill" :class="statusClass(row.status)">
            <span class="status-dot" />
            {{ row.status }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="本地地址" min-width="160">
        <template #default="{ row }">
          <span class="mono">{{ row.localAddr || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="远端地址" min-width="180">
        <template #default="{ row }">
          <span class="mono">{{ row.remoteAddr || (row.requestedRandom ? '等待分配' : '-') }}</span>
          <el-tag v-if="row.requestedRandom" size="small" type="info" class="random-tag">随机</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="错误" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">
          <span class="error-text">{{ row.err || '-' }}</span>
        </template>
      </el-table-column>
    </el-table>
    <div v-if="!filteredProxies.length" class="empty-state">
      {{ proxies.length ? '没有匹配的代理' : '暂无代理映射' }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElButton, ElInput, ElOption, ElSelect, ElTable, ElTableColumn, ElTag } from 'element-plus'
import { useDashboard } from '../composables/useDashboard'
import type { FostProxyStatus } from '../api/fost'

const { status, statusError, refreshStatus } = useDashboard()
const keyword = ref('')
const statusFilter = ref('all')

const proxies = computed<FostProxyStatus[]>(() => status.value?.proxies ?? [])
const summary = computed(() => status.value?.summary ?? {
  total: 0,
  running: 0,
  waiting: 0,
  error: 0,
  randomTotal: 0,
  randomResolved: 0,
})

const filteredProxies = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return proxies.value.filter((p) => {
    if (statusFilter.value === 'error' && p.status !== 'error' && p.status !== 'failed') return false
    if (statusFilter.value !== 'all' && statusFilter.value !== 'error' && p.status !== statusFilter.value) return false
    if (!kw) return true
    return (
      p.name.toLowerCase().includes(kw) ||
      p.localAddr.toLowerCase().includes(kw) ||
      p.remoteAddr.toLowerCase().includes(kw)
    )
  })
})

const statusClass = (s: string) => {
  if (s === 'running') return 'running'
  if (s === 'error' || s === 'failed') return 'error'
  return 'waiting'
}
</script>

<style scoped lang="scss">
.toolbar {
  display: flex;
  gap: $spacing-md;
  margin-bottom: $spacing-md;
  flex-wrap: wrap;
}

.search-input {
  width: 220px;
}

.filter-select {
  width: 120px;
}

.random-tag {
  margin-left: $spacing-sm;
}

.error-text {
  color: $color-danger;
}
</style>
