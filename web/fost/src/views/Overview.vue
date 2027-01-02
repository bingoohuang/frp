<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">总览</h1>
        <p class="page-subtitle">fost 客户端运行状态一览</p>
      </div>
      <el-button size="small" @click="refreshStatus">刷新</el-button>
    </div>

    <div v-if="statusError" class="error-banner">{{ statusError }}</div>

    <div class="metric-grid">
      <div class="metric-card">
        <div class="metric-label">frps 连接</div>
        <div class="metric-value">
          <span class="status-pill" :class="connected ? 'running' : 'waiting'">
            <span class="status-dot" />
            {{ connected ? '已连接' : '连接中' }}
          </span>
        </div>
        <div class="metric-note mono">{{ serverAddress }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">代理映射</div>
        <div class="metric-value">{{ summary.running }} / {{ summary.total }}</div>
        <div class="metric-note">运行中 / 总数</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">本地 SOCKS5</div>
        <div class="metric-value">{{ localProxy.enabled ? '已启用' : '未启用' }}</div>
        <div class="metric-note mono">{{ localProxy.listenAddr || '-' }}</div>
      </div>
      <div class="metric-card">
        <div class="metric-label">运行时长</div>
        <div class="metric-value">{{ duration }}</div>
        <div class="metric-note">启动于 {{ startTime }}</div>
      </div>
    </div>

    <div class="card-section">
      <h2 class="section-title">连接与进程</h2>
      <el-card shadow="never">
        <div v-if="!info && !status" class="empty-state">加载中...</div>
        <table v-else class="kv-table">
          <tbody>
            <tr>
              <th>frps 地址</th>
              <td class="mono">{{ serverAddress }}</td>
            </tr>
            <tr>
              <th>服务模式</th>
              <td>{{ info?.serviceMode === 'service' ? '系统服务' : '前台运行' }}</td>
            </tr>
            <tr>
              <th>进程</th>
              <td class="mono">
                PID {{ process.pid }} · CPU {{ process.cpuPercent.toFixed(1) }}% ·
                RSS {{ formatBytes(process.memUsed) }} / {{ formatBytes(process.memTotal) }} ·
                {{ process.goroutines }} goroutines
              </td>
            </tr>
            <tr>
              <th>版本</th>
              <td class="mono">fost {{ info?.version || '-' }} · frp {{ info?.frpVersion || '-' }}</td>
            </tr>
            <tr>
              <th>运行环境</th>
              <td class="mono">
                {{ info?.goVersion || '-' }} · {{ info?.os || '-' }}/{{ info?.arch || '-' }} ·
                {{ info?.hostname || '-' }}
              </td>
            </tr>
            <tr>
              <th>随机远端端口</th>
              <td>
                <span v-if="summary.randomTotal">
                  {{ summary.randomResolved }} / {{ summary.randomTotal }} 已分配
                </span>
                <span v-else>无随机端口映射</span>
              </td>
            </tr>
            <tr>
              <th>Web UI</th>
              <td class="mono">
                http://{{ info?.admin.addr || '127.0.0.1' }}:{{ info?.admin.port || '-' }}/static/
                (用户 {{ info?.admin.user || '-' }})
              </td>
            </tr>
          </tbody>
        </table>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElCard, ElButton } from 'element-plus'
import { useDashboard } from '../composables/useDashboard'
import { formatBytes, formatDuration, formatTime } from '../utils/format'

const { info, status, connected, statusError, refreshStatus } = useDashboard()

const summary = computed(() => status.value?.summary ?? {
  total: 0,
  running: 0,
  waiting: 0,
  error: 0,
  randomTotal: 0,
  randomResolved: 0,
})
const process = computed(() => status.value?.process ?? {
  cpuPercent: 0,
  memUsed: 0,
  memTotal: 0,
  goroutines: 0,
  pid: 0,
})
const localProxy = computed(() => status.value?.localProxy ?? info.value?.localProxy ?? {
  enabled: false,
  type: '',
  listenAddr: '',
  username: '',
  hasAuth: false,
})
const serverAddress = computed(() => {
  const s = info.value?.server
  return s?.host ? `${s.host}:${s.port}` : '-'
})
const duration = computed(() => formatDuration(status.value?.uptimeSeconds ?? info.value?.uptimeSeconds ?? 0))
const startTime = computed(() => formatTime(status.value?.startedAt || info.value?.startedAt || ''))
</script>
